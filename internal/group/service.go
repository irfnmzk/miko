package group

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	minimumPeople     = 2
	minimumBotsAlone  = 2
	maximumMembers    = 10
	maxNameLength     = 60
	lastMessageLength = 200
)

type Publisher interface {
	Publish(event api.Event)
	PublishTo(memberID string, event api.Event)
}

type Options struct {
	Store      *store.Store
	Sessions   *session.Service
	Publisher  Publisher
	Root       string
	BotChanged func(ctx context.Context, sessionID string)
	PCFolder   func(ctx context.Context, botID string) (string, bool)
	Now        func() time.Time
}

type Service struct {
	options Options
	mutex   sync.Mutex
	queues  map[string][]delivery
	active  map[string]*activeDelivery
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, queues: map[string][]delivery{}, active: map[string]*activeDelivery{}}
}

func (service *Service) Create(ctx context.Context, request api.CreateGroupRequest) (api.Group, error) {
	ownerID := member.CurrentID(ctx)
	people, err := service.checkPeople(ctx, ownerID, request.PeopleIDs)
	if err != nil {
		return api.Group{}, err
	}
	members, err := service.checkMembers(ctx, request.BotIDs, len(people))
	if err != nil {
		return api.Group{}, err
	}
	for _, bot := range members {
		if bot.OwnerID != ownerID {
			return api.Group{}, errNotYourBot
		}
	}
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = defaultName(service.participantNames(ctx, members, people, ownerID))
	}
	if len([]rune(name)) > maxNameLength {
		return api.Group{}, problem.New("Keep the group name under 60 characters.")
	}
	id := newID()
	folder := filepath.Join(service.options.Root, id)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return api.Group{}, err
	}
	chat, err := service.options.Sessions.CreateGroupChat(ctx, folder, name)
	if err != nil {
		return api.Group{}, err
	}
	now := service.options.Now()
	record := store.Group{ID: id, OwnerID: ownerID, Name: name, SessionID: chat.ID, BotIDs: botIDs(members), PeopleIDs: people, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateGroup(ctx, record); err != nil {
		return api.Group{}, err
	}
	return service.publish(ctx, id)
}

func (service *Service) List(ctx context.Context) ([]api.Group, error) {
	viewerID := member.CurrentID(ctx)
	records, err := service.options.Store.GroupsOf(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	groups := make([]api.Group, 0, len(records))
	for _, record := range records {
		groups = append(groups, service.toAPI(ctx, record, viewerID))
	}
	return groups, nil
}

func (service *Service) Update(ctx context.Context, id string, request api.UpdateGroupRequest) (api.Group, error) {
	record, err := service.groupOfViewer(ctx, id)
	if err != nil {
		return api.Group{}, err
	}
	audience := record.PeopleIDs
	if request.Name != nil {
		if err := service.rename(ctx, record, *request.Name); err != nil {
			return api.Group{}, err
		}
	}
	if request.SectionID != nil || request.Pinned != nil {
		if err := service.place(ctx, record, request); err != nil {
			return api.Group{}, err
		}
	}
	if request.BotIDs != nil {
		if err := service.checkBotChanges(ctx, record, request.BotIDs); err != nil {
			return api.Group{}, err
		}
		members, err := service.checkMembers(ctx, request.BotIDs, len(record.PeopleIDs))
		if err != nil {
			return api.Group{}, err
		}
		if err := service.options.Store.SetGroupMembers(ctx, id, botIDs(members)); err != nil {
			return api.Group{}, err
		}
	}
	if request.PeopleIDs != nil {
		if err := service.changePeople(ctx, record, request.PeopleIDs); err != nil {
			return api.Group{}, err
		}
	}
	updated, err := service.publish(ctx, id)
	if err != nil {
		return api.Group{}, err
	}
	service.publishRemovedTo(goneFrom(audience, updated.PeopleIDs), id)
	return service.groupForViewer(ctx, id)
}

func (service *Service) groupForViewer(ctx context.Context, id string) (api.Group, error) {
	viewerID := member.CurrentID(ctx)
	record, err := service.options.Store.GroupFor(ctx, id, viewerID)
	if err != nil {
		return api.Group{}, nil
	}
	return service.toAPI(ctx, record, viewerID), nil
}

func goneFrom(before []string, after []string) []string {
	gone := []string{}
	for _, id := range before {
		if !contains(after, id) {
			gone = append(gone, id)
		}
	}
	return gone
}

func (service *Service) place(ctx context.Context, record store.Group, request api.UpdateGroupRequest) error {
	sectionID, pinned := record.SectionID, record.Pinned
	if request.SectionID != nil {
		sectionID = *request.SectionID
	}
	if request.Pinned != nil {
		pinned = *request.Pinned
	}
	if err := service.checkSection(ctx, sectionID); err != nil {
		return err
	}
	return service.options.Store.PlaceGroup(ctx, record.ID, member.CurrentID(ctx), sectionID, pinned, service.options.Now())
}

func (service *Service) checkSection(ctx context.Context, sectionID string) error {
	if sectionID == "" {
		return nil
	}
	section, err := service.options.Store.Section(ctx, sectionID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && section.OwnerID != member.CurrentID(ctx)) {
		return problem.New("That section no longer exists.")
	}
	return err
}

func (service *Service) rename(ctx context.Context, record store.Group, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return problem.New("Give the group a name.")
	}
	if len([]rune(name)) > maxNameLength {
		return problem.New("Keep the group name under 60 characters.")
	}
	if err := service.options.Store.RenameGroup(ctx, record.ID, name, service.options.Now()); err != nil {
		return err
	}
	return service.options.Store.SetSessionTitle(ctx, record.SessionID, name)
}

func (service *Service) Delete(ctx context.Context, id string) error {
	record, err := service.groupOfViewer(ctx, id)
	if err != nil {
		return err
	}
	if record.OwnerID != member.CurrentID(ctx) {
		return errNotGroupOwner
	}
	if err := service.options.Store.DeleteGroup(ctx, id); err != nil {
		return err
	}
	service.dropDeliveriesOf(id)
	service.publishRemovedTo(record.PeopleIDs, id)
	return nil
}

func (service *Service) checkMembers(ctx context.Context, ids []string, people int) ([]store.Bot, error) {
	members := []store.Bot{}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		record, err := service.options.Store.Bot(ctx, id)
		if errors.Is(err, store.ErrNotFound) || (err == nil && !record.ArchivedAt.IsZero()) {
			return nil, problem.New("One of the chosen bots no longer exists.")
		}
		if err != nil {
			return nil, err
		}
		members = append(members, record)
	}
	if len(members) > maximumMembers {
		return nil, problem.New("A group can have up to 10 bots.")
	}
	if people < minimumPeople && len(members) < minimumBotsAlone {
		return nil, problem.New("Add at least one other person, or two bots. To talk with one bot, use its own chat.")
	}
	return members, nil
}

func (service *Service) publish(ctx context.Context, id string) (api.Group, error) {
	record, err := service.options.Store.Group(ctx, id)
	if err != nil {
		return api.Group{}, err
	}
	var shown api.Group
	for _, personID := range record.PeopleIDs {
		placed, err := service.options.Store.GroupFor(ctx, id, personID)
		if err != nil {
			continue
		}
		group := service.toAPI(ctx, placed, personID)
		service.options.Publisher.PublishTo(personID, api.Event{Type: api.EventGroupChanged, GroupID: id, Group: &group})
		shown = group
	}
	return shown, nil
}

func (service *Service) toAPI(ctx context.Context, record store.Group, viewerID string) api.Group {
	members := []string{}
	waiting := []api.WaitingItem{}
	for _, bot := range service.liveMembers(ctx, record) {
		members = append(members, bot.ID)
		if bot.OwnerID == viewerID {
			waiting = append(waiting, service.options.Sessions.WaitingItems(ctx, record.SessionID, bot.ID)...)
		}
	}
	last := service.lastMessage(ctx, record)
	for index := range waiting {
		waiting[index].GroupID = record.ID
		waiting[index].GroupName = record.Name
	}
	return api.Group{
		LastMessage:   last.text,
		LastSpeakerID: last.speakerID,
		LastPersonID:  last.personID,
		LastMessageAt: last.at,
		NeedsYou:      len(waiting) > 0,
		Waiting:       waiting,
		ID:            record.ID,
		OwnerID:       record.OwnerID,
		Name:          record.Name,
		SessionID:     record.SessionID,
		SectionID:     record.SectionID,
		Pinned:        record.Pinned,
		BotIDs:        members,
		PeopleIDs:     record.PeopleIDs,
		WaitingBotIDs: service.waitingIn(record.ID),
		CreatedAt:     record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:     record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) liveMembers(ctx context.Context, record store.Group) []store.Bot {
	members := []store.Bot{}
	for _, id := range record.BotIDs {
		bot, err := service.options.Store.Bot(ctx, id)
		if err != nil || !bot.ArchivedAt.IsZero() {
			continue
		}
		members = append(members, bot)
	}
	return members
}

func (service *Service) participantNames(ctx context.Context, members []store.Bot, people []string, ownerID string) []string {
	names := []string{}
	for _, bot := range members {
		names = append(names, bot.Name)
	}
	if len(names) > 0 {
		return names
	}
	for _, personID := range people {
		if personID == ownerID {
			continue
		}
		if record, err := service.options.Store.Member(ctx, personID); err == nil {
			names = append(names, record.Name)
		}
	}
	return names
}

func defaultName(names []string) string {
	name := strings.Join(names, ", ")
	if len([]rune(name)) > maxNameLength {
		return string([]rune(name)[:maxNameLength-1]) + "…"
	}
	return name
}

func botIDs(members []store.Bot) []string {
	ids := make([]string, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.ID)
	}
	return ids
}

func newID() string {
	buffer := make([]byte, 8)
	rand.Read(buffer)
	return hex.EncodeToString(buffer)
}

type lastMessage struct {
	text      string
	speakerID string
	personID  string
	at        string
}

func (service *Service) lastMessage(ctx context.Context, record store.Group) lastMessage {
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return lastMessage{}
	}
	messages := conversation(items)
	if len(messages) == 0 {
		return lastMessage{}
	}
	item := messages[len(messages)-1]
	speakerID, personID := "", ""
	switch {
	case item.Kind == store.ItemHandoff:
		speakerID = decodeHandoff(item).FromBotID
	case item.Role == store.RoleAssistant:
		speakerID = decodeMessage(item).BotID
	default:
		personID = decodeMessage(item).MemberID
	}
	return lastMessage{
		text:      shorten(strings.Join(strings.Fields(item.Text), " "), lastMessageLength),
		speakerID: speakerID,
		personID:  personID,
		at:        item.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) PublishOfSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.GroupOfSession(ctx, sessionID)
	if err != nil {
		return
	}
	service.publish(ctx, record.ID)
}
