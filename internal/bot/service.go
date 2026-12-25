package bot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/background"
	"github.com/irfnmzk/miko/internal/connection"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/inbox"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
	"github.com/irfnmzk/miko/internal/vault"
	"github.com/irfnmzk/miko/internal/watcher"
	"github.com/irfnmzk/miko/internal/worktree"
)

const (
	toolServerName   = "miko"
	lastReplyLength  = 300
	unnamedBotName   = "New bot"
	firstBotName     = "Miko"
	maxBotNameLength = 60
)

type Publisher interface {
	Publish(event api.Event)
	PublishTo(memberID string, event api.Event)
}

type Options struct {
	Store       *store.Store
	Sessions    *session.Service
	Publisher   Publisher
	Root        string
	ToolsURL    string
	Machine     harness.Machine
	Reach       func(ctx context.Context, botID string) error
	MoveState   func(botID string) *api.BotMove
	Computers   *fleet.Service
	Screen      ScreenControl
	Routines    *routine.Service
	Watchers    *watcher.Service
	Connections *connection.Service
	Vault       *vault.Service
	Threads     *thread.Service
	Worktrees   *worktree.Service
	Inbox       *inbox.Service
	Background  *background.Service
	Machines    harness.MachineFinder
	CheckNewBot func(ctx context.Context, memberID string) error
	Now         func() time.Time
}

type Service struct {
	options      Options
	mutex        sync.Mutex
	tokens       map[toolOwner]string
	toolVisits   map[string]int
	screenTokens map[string]string
	screenHolds  map[string]time.Time
	waking       map[string]bool
	toldOffline  map[string]bool
	injected     map[string]int
	memoryMutex  sync.Mutex
	importMutex  sync.Mutex
	firstMutex   sync.Mutex
	reviewing    map[string]bool
	letters      map[string][]letter
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, tokens: map[toolOwner]string{}, toolVisits: map[string]int{}, screenTokens: map[string]string{}, screenHolds: map[string]time.Time{}, waking: map[string]bool{}, toldOffline: map[string]bool{}, injected: map[string]int{}, reviewing: map[string]bool{}, letters: map[string][]letter{}}
}

func (service *Service) Create(ctx context.Context, request api.CreateBotRequest) (api.Bot, error) {
	ownerID := member.CurrentID(ctx)
	if err := service.checkNewBot(ctx, ownerID); err != nil {
		return api.Bot{}, err
	}
	name, greeting := nameAndGreeting(request.Name)
	picture, err := checkPicture(request.Picture)
	if err != nil {
		return api.Bot{}, err
	}
	id := newID()
	home := service.homeOf(id)
	if err := os.MkdirAll(home, 0o700); err != nil {
		return api.Bot{}, err
	}
	selection := api.SelectionRequest{Harness: request.Harness, Model: request.Model, ModelOptions: request.ModelOptions}
	chat, err := service.options.Sessions.CreateBotChat(ctx, home, name, selection)
	if err != nil {
		return api.Bot{}, err
	}
	now := service.options.Now()
	top, err := service.options.Store.TopBotPosition(ctx, ownerID)
	if err != nil {
		return api.Bot{}, err
	}
	record := store.Bot{ID: id, OwnerID: ownerID, Name: name, SessionID: chat.ID, Position: top, CreatedAt: now, UpdatedAt: now}
	setPicture(&record, picture)
	if err := service.options.Store.CreateBot(ctx, record); err != nil {
		return api.Bot{}, err
	}
	if err := service.options.Store.MarkIdentityImported(ctx, id); err != nil {
		return api.Bot{}, err
	}
	service.introduceOwner(ctx, record)
	created := service.publish(ctx, record)
	if err := service.options.Sessions.StartHiddenTurn(ctx, chat.ID, session.TriggerCreated, greeting); err != nil {
		return api.Bot{}, err
	}
	return created, nil
}

func (service *Service) CreateFirst(ctx context.Context, request api.CreateBotRequest) (api.Bot, bool, error) {
	service.firstMutex.Lock()
	defer service.firstMutex.Unlock()
	hadBots, err := service.options.Store.EverHadBotsOf(ctx, member.CurrentID(ctx))
	if err != nil || hadBots {
		return api.Bot{}, false, err
	}
	request.Name = firstBotName
	created, err := service.Create(ctx, request)
	return created, err == nil, err
}

func nameAndGreeting(requested string) (string, string) {
	name := strings.TrimSpace(requested)
	if name == "" {
		return unnamedBotName, unnamedGreetingPrompt
	}
	return name, greetingPrompt
}

func checkBotName(requested string) (string, error) {
	name := strings.TrimSpace(requested)
	if name == "" {
		return "", problem.New("Give the bot a name.")
	}
	if len([]rune(name)) > maxBotNameLength {
		return "", problem.New("Keep the bot name under 60 characters.")
	}
	return name, nil
}

func checkSection(ctx context.Context, records *store.Store, sectionID string) error {
	if sectionID == "" {
		return nil
	}
	section, err := records.Section(ctx, sectionID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && section.OwnerID != member.CurrentID(ctx)) {
		return problem.New("That section no longer exists.")
	}
	return err
}

func (service *Service) List(ctx context.Context) ([]api.Bot, error) {
	viewerID := member.CurrentID(ctx)
	records, err := service.options.Store.BotsVisibleTo(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	bots := make([]api.Bot, 0, len(records))
	for _, record := range records {
		bots = append(bots, service.viewFor(ctx, record, viewerID))
	}
	return bots, nil
}

func (service *Service) Update(ctx context.Context, id string, request api.UpdateBotRequest) (api.Bot, error) {
	record, err := service.ownBot(ctx, id)
	if err != nil {
		return api.Bot{}, err
	}
	if request.Name != nil {
		name, err := checkBotName(*request.Name)
		if err != nil {
			return api.Bot{}, err
		}
		record.Name = name
	}
	if request.Picture != nil {
		picture, err := checkPicture(request.Picture)
		if err != nil {
			return api.Bot{}, err
		}
		setPicture(&record, picture)
	}
	if request.Label != nil {
		record.Label = strings.TrimSpace(*request.Label)
	}
	if request.Pinned != nil {
		record.Pinned = *request.Pinned
	}
	if request.Hidden != nil {
		record.Hidden = *request.Hidden
	}
	if request.SectionID != nil {
		if err := checkSection(ctx, service.options.Store, *request.SectionID); err != nil {
			return api.Bot{}, err
		}
		record.SectionID = *request.SectionID
	}
	previousAudience := []string(nil)
	if request.ShareWith != nil || request.ShareWithAll != nil {
		previousAudience, err = service.options.Store.BotAudience(ctx, id)
		if err != nil {
			return api.Bot{}, err
		}
		if service.options.Computers != nil && service.options.Computers.OnPC(ctx, id) {
			return api.Bot{}, problem.New("A bot on a PC cannot be shared. Move it to a container computer first.")
		}
		everyone := request.ShareWithAll != nil && *request.ShareWithAll
		seen := map[string]bool{}
		wanted := make([]string, 0, len(request.ShareWith))
		for _, memberID := range request.ShareWith {
			memberID = strings.TrimSpace(memberID)
			if memberID == "" || memberID == record.OwnerID || seen[memberID] {
				continue
			}
			person, err := service.options.Store.Member(ctx, memberID)
			if err != nil || person.Removed() {
				return api.Bot{}, problem.New("That workspace member no longer exists.")
			}
			seen[memberID] = true
			wanted = append(wanted, memberID)
		}
		if err := service.options.Store.SetBotShares(ctx, id, wanted, everyone); err != nil {
			return api.Bot{}, err
		}
	}
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateBot(ctx, record); err != nil {
		return api.Bot{}, err
	}
	service.publishRemovedShares(ctx, record, previousAudience)
	return service.publish(ctx, record), nil
}

func (service *Service) Archive(ctx context.Context, id string) error {
	record, err := service.ownBot(ctx, id)
	if err != nil {
		return err
	}
	return service.archive(ctx, record)
}

func (service *Service) archive(ctx context.Context, record store.Bot) error {
	record.ArchivedAt = service.options.Now()
	record.UpdatedAt = record.ArchivedAt
	if err := service.options.Store.UpdateBot(ctx, record); err != nil {
		return err
	}
	if service.options.Background != nil {
		service.options.Background.KillAllOf(record.ID)
	}
	removed := service.publicView(service.toAPI(ctx, record))
	service.options.Publisher.Publish(api.Event{Type: api.EventBotRemoved, Bot: &removed})
	return nil
}

func (service *Service) Jobs(ctx context.Context, id string) ([]api.Job, error) {
	if _, err := service.ownBot(ctx, id); err != nil {
		return nil, err
	}
	records, err := service.options.Store.Jobs(ctx, id)
	if err != nil {
		return nil, err
	}
	jobs := make([]api.Job, 0, len(records))
	for _, record := range records {
		jobs = append(jobs, toAPIJob(record))
	}
	return jobs, nil
}

func (service *Service) RestoreJob(ctx context.Context, id string, version int) (api.Bot, error) {
	record, err := service.ownBot(ctx, id)
	if err != nil {
		return api.Bot{}, err
	}
	jobs, err := service.options.Store.Jobs(ctx, id)
	if err != nil {
		return api.Bot{}, err
	}
	for _, job := range jobs {
		if job.Version == version {
			if _, err := service.addJobVersion(ctx, record, job.Text, sourceRestored); err != nil {
				return api.Bot{}, err
			}
			return service.publish(ctx, record), nil
		}
	}
	return api.Bot{}, store.ErrNotFound
}

func (service *Service) Memory(ctx context.Context, id string) (api.BotMemory, error) {
	if _, err := service.ownBot(ctx, id); err != nil {
		return api.BotMemory{}, err
	}
	text := service.identityText(ctx, id, identityMemory)
	return api.BotMemory{Text: text, Bytes: len(text), Limit: memoryCharLimit}, nil
}

func (service *Service) addJobVersion(ctx context.Context, record store.Bot, text string, source string) (int, error) {
	current, err := service.options.Store.CurrentJob(ctx, record.ID)
	if err != nil {
		return 0, err
	}
	job := store.Job{BotID: record.ID, Version: current.Version + 1, Text: text, Source: source, CreatedAt: service.options.Now()}
	return job.Version, service.options.Store.AddJob(ctx, job)
}

func (service *Service) publishRemovedShares(ctx context.Context, record store.Bot, previousAudience []string) {
	if previousAudience == nil {
		return
	}
	currentAudience, err := service.options.Store.BotAudience(ctx, record.ID)
	if err != nil {
		return
	}
	current := make(map[string]bool, len(currentAudience))
	for _, memberID := range currentAudience {
		current[memberID] = true
	}
	removed := service.publicView(service.toAPI(ctx, record))
	for _, memberID := range previousAudience {
		if memberID != record.OwnerID && !current[memberID] {
			service.options.Publisher.PublishTo(memberID, api.Event{Type: api.EventBotRemoved, Bot: &removed})
		}
	}
}

func (service *Service) publish(ctx context.Context, record store.Bot) api.Bot {
	converted := service.toAPI(ctx, record)
	service.options.Publisher.PublishTo(record.OwnerID, api.Event{Type: api.EventBotChanged, Bot: &converted})
	audience, err := service.options.Store.BotAudience(ctx, record.ID)
	if err != nil {
		return converted
	}
	shown := service.publicView(converted)
	for _, memberID := range audience {
		if memberID != record.OwnerID {
			service.options.Publisher.PublishTo(memberID, api.Event{Type: api.EventBotChanged, Bot: &shown})
		}
	}
	return converted
}

func (service *Service) PublishBot(ctx context.Context, id string) {
	if bot, err := service.options.Store.Bot(ctx, id); err == nil && bot.ArchivedAt.IsZero() {
		service.publish(ctx, bot)
	}
}

func (service *Service) PublishBotOfSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || record.BotID == "" {
		return
	}
	if bot, err := service.options.Store.Bot(ctx, record.BotID); err == nil && bot.ArchivedAt.IsZero() {
		service.publish(ctx, bot)
	}
}

func (service *Service) toAPI(ctx context.Context, record store.Bot) api.Bot {
	cloud := service.cloudState(ctx, record.ID)
	job, _ := service.options.Store.CurrentJob(ctx, record.ID)
	reply := service.lastReply(ctx, record)
	waiting := service.waitingFor(ctx, record)
	shares, _ := service.options.Store.BotShares(ctx, record.ID)
	sharedWithAll := false
	sharedWith := make([]string, 0, len(shares))
	for _, memberID := range shares {
		if memberID == store.ShareEveryone {
			sharedWithAll = true
			continue
		}
		sharedWith = append(sharedWith, memberID)
	}
	return api.Bot{
		ID:              record.ID,
		OwnerID:         record.OwnerID,
		Name:            record.Name,
		Picture:         pictureOf(record),
		Label:           record.Label,
		SessionID:       record.SessionID,
		Pinned:          record.Pinned,
		Hidden:          record.Hidden,
		SectionID:       record.SectionID,
		Position:        record.Position,
		Shared:          len(shares) > 0,
		SharedWith:      sharedWith,
		SharedWithAll:   sharedWithAll,
		Job:             toAPIJob(job),
		Running:         service.options.Sessions.IsWorking(record.SessionID),
		Computer:        service.computerState(record.ID),
		ComputerID:      service.computerID(ctx, record.ID),
		Save:            service.saveState(ctx, record.ID),
		Move:            service.moveState(record.ID),
		ComputerStep:    service.computerStep(record.ID, cloud),
		ComputerProblem: cloud.Problem,
		LastReply:       reply.text,
		LastReplyAt:     reply.at,
		WorkingIn:       service.workingIn(record.ID),
		NeedsYou:        len(waiting) > 0,
		Waiting:         waiting,
		CreatedAt:       record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:       record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) computerID(ctx context.Context, botID string) string {
	computerID, _ := service.options.Store.BotComputer(ctx, botID)
	return computerID
}

func (service *Service) moveState(botID string) *api.BotMove {
	if service.options.MoveState == nil {
		return nil
	}
	return service.options.MoveState(botID)
}

func (service *Service) IsBusy(ctx context.Context, botID string) bool {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return false
	}
	return service.options.Sessions.IsWorking(record.SessionID) || service.threadRunning(ctx, botID)
}

func (service *Service) StopWork(ctx context.Context, botID string) error {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	if err := service.options.Sessions.Cancel(ctx, record.SessionID); err != nil {
		return fmt.Errorf("stop chat of bot %s: %w", botID, err)
	}
	return service.stopThreads(ctx, botID)
}

func (service *Service) workingIn(botID string) string {
	return ""
}

type reply struct {
	text string
	at   string
}

func (service *Service) lastReply(ctx context.Context, record store.Bot) reply {
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return reply{}
	}
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		text := strings.TrimSpace(item.Text)
		if item.Kind == store.ItemMessage && item.Role == store.RoleAssistant && text != "" {
			return reply{text: firstRunes(text, lastReplyLength), at: item.CreatedAt.UTC().Format(time.RFC3339Nano)}
		}
	}
	return reply{}
}

func firstRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit])
}

func toAPIJob(job store.Job) api.Job {
	converted := api.Job{Version: job.Version, Text: job.Text, Source: job.Source}
	if !job.CreatedAt.IsZero() {
		converted.CreatedAt = job.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
	return converted
}

func (service *Service) homeOf(id string) string {
	return filepath.Join(service.options.Root, id, "home")
}

type toolOwner struct {
	botID        string
	threadID     string
	runSessionID string
}

func (service *Service) toolServer(botID string) harness.ToolServer {
	return service.toolServerFor(toolOwner{botID: botID})
}

func (service *Service) toolServerFor(owner toolOwner) harness.ToolServer {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	token, found := service.tokens[owner]
	if !found {
		token = newID() + newID()
		service.tokens[owner] = token
	}
	return harness.ToolServer{
		Name:    toolServerName,
		URL:     service.options.ToolsURL,
		Headers: []harness.Header{{Name: "Authorization", Value: "Bearer " + token}},
	}
}

func (service *Service) ownerOfToken(token string) (toolOwner, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for owner, candidate := range service.tokens {
		if candidate == token && token != "" {
			return owner, true
		}
	}
	return toolOwner{}, false
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (service *Service) ScreenToken(ctx context.Context, id string) (string, error) {
	if _, err := service.ownBot(ctx, id); err != nil {
		return "", err
	}
	service.mutex.Lock()
	defer service.mutex.Unlock()
	token, found := service.screenTokens[id]
	if !found {
		token = newID() + newID()
		service.screenTokens[id] = token
	}
	return token, nil
}
