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
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	minimumMembers    = 2
	maximumMembers    = 10
	maxNameLength     = 60
	lastMessageLength = 200
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store      *store.Store
	Sessions   *session.Service
	Publisher  Publisher
	Root       string
	BotChanged func(ctx context.Context, sessionID string)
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
	members, err := service.checkMembers(ctx, request.BotIDs)
	if err != nil {
		return api.Group{}, err
	}
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = defaultName(members)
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
	record := store.Group{ID: id, Name: name, SessionID: chat.ID, BotIDs: botIDs(members), CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateGroup(ctx, record); err != nil {
		return api.Group{}, err
	}
	return service.publish(ctx, id)
}

func (service *Service) List(ctx context.Context) ([]api.Group, error) {
	records, err := service.options.Store.Groups(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]api.Group, 0, len(records))
	for _, record := range records {
		groups = append(groups, service.toAPI(ctx, record))
	}
	return groups, nil
}

func (service *Service) Update(ctx context.Context, id string, request api.UpdateGroupRequest) (api.Group, error) {
	record, err := service.options.Store.Group(ctx, id)
	if err != nil {
		return api.Group{}, err
	}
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
		members, err := service.checkMembers(ctx, request.BotIDs)
		if err != nil {
			return api.Group{}, err
		}
		if err := service.options.Store.SetGroupMembers(ctx, id, botIDs(members)); err != nil {
			return api.Group{}, err
		}
	}
	return service.publish(ctx, id)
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
	return service.options.Store.PlaceGroup(ctx, record.ID, sectionID, pinned, service.options.Now())
}

func (service *Service) checkSection(ctx context.Context, sectionID string) error {
	if sectionID == "" {
		return nil
	}
	_, err := service.options.Store.Section(ctx, sectionID)
	if errors.Is(err, store.ErrNotFound) {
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
	if err := service.options.Store.DeleteGroup(ctx, id); err != nil {
		return err
	}
	service.dropDeliveriesOf(id)
	service.options.Publisher.Publish(api.Event{Type: api.EventGroupRemoved, GroupID: id})
	return nil
}

func (service *Service) checkMembers(ctx context.Context, ids []string) ([]store.Bot, error) {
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
	if len(members) < minimumMembers || len(members) > maximumMembers {
		return nil, problem.New("A group needs 2 to 10 bots.")
	}
	return members, nil
}

func (service *Service) publish(ctx context.Context, id string) (api.Group, error) {
	record, err := service.options.Store.Group(ctx, id)
	if err != nil {
		return api.Group{}, err
	}
	group := service.toAPI(ctx, record)
	service.options.Publisher.Publish(api.Event{Type: api.EventGroupChanged, GroupID: id, Group: &group})
	return group, nil
}

func (service *Service) toAPI(ctx context.Context, record store.Group) api.Group {
	members := []string{}
	for _, member := range service.liveMembers(ctx, record) {
		members = append(members, member.ID)
	}
	last := service.lastMessage(ctx, record)
	waiting := service.options.Sessions.WaitingItems(ctx, record.SessionID, "")
	for index := range waiting {
		waiting[index].GroupID = record.ID
		waiting[index].GroupName = record.Name
	}
	return api.Group{
		LastMessage:   last.text,
		LastSpeakerID: last.speakerID,
		LastMessageAt: last.at,
		NeedsYou:      len(waiting) > 0,
		Waiting:       waiting,
		ID:            record.ID,
		Name:          record.Name,
		SessionID:     record.SessionID,
		SectionID:     record.SectionID,
		Pinned:        record.Pinned,
		BotIDs:        members,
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

func defaultName(members []store.Bot) string {
	names := make([]string, 0, len(members))
	for _, member := range members {
		names = append(names, member.Name)
	}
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
	speakerID := ""
	switch {
	case item.Kind == store.ItemHandoff:
		speakerID = decodeHandoff(item).FromBotID
	case item.Role == store.RoleAssistant:
		speakerID = decodeMessage(item).BotID
	}
	return lastMessage{
		text:      shorten(strings.Join(strings.Fields(item.Text), " "), lastMessageLength),
		speakerID: speakerID,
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
