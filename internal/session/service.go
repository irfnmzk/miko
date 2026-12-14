package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const titleLength = 60

const (
	TriggerUser    = "user message"
	TriggerCreated = "bot created"
)

const interruptedNotice = "Interrupted: miko stopped while this turn was running."

var (
	ErrTurnRunning = errors.New("a turn is already running in this session")
	ErrEmptyText   = errors.New("message text is empty")
	errCompacting  = errors.New("the session is being compacted")
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store           *store.Store
	Harnesses       []harness.Harness
	BotHarness      harness.Harness
	BotMachine      harness.Machine
	Hooks           Hooks
	AttachmentsRoot string
	Publisher       Publisher
	ScratchRoot     string
	WorktreesRoot   string
	Now             func() time.Time
}

type Service struct {
	options         Options
	turns           sync.Mutex
	running         map[string]*turn
	queued          map[string][]continuation
	compacted       map[string]bool
	compacting      map[string]chan struct{}
	idleCompactions map[string]time.Time
	notes           map[string][]string
	turnListener    TurnListener
	closing         bool
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{
		options:         options,
		running:         map[string]*turn{},
		queued:          map[string][]continuation{},
		compacted:       map[string]bool{},
		compacting:      map[string]chan struct{}{},
		idleCompactions: map[string]time.Time{},
		notes:           map[string][]string{},
	}
}

func (service *Service) Sessions(ctx context.Context) ([]api.Session, error) {
	records, err := service.options.Store.Sessions(ctx)
	if err != nil {
		return nil, err
	}
	sessions := make([]api.Session, 0, len(records))
	for _, record := range records {
		sessions = append(sessions, service.toAPISession(record))
	}
	return sessions, nil
}

func (service *Service) Items(ctx context.Context, sessionID string) ([]api.Item, error) {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return nil, err
	}
	records, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	items := make([]api.Item, 0, len(records))
	for _, record := range records {
		items = append(items, toAPIItem(record))
	}
	return items, nil
}

func (service *Service) SendMessage(ctx context.Context, sessionID string, request api.SendMessageRequest) (api.Item, error) {
	text := strings.TrimSpace(request.Text)
	if text == "" && len(request.AttachmentIDs) == 0 {
		return api.Item{}, ErrEmptyText
	}
	attachments, err := service.uploadedAttachments(request.AttachmentIDs)
	if err != nil {
		return api.Item{}, err
	}
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return api.Item{}, err
	}
	current, err := service.beginTurn(ctx, sessionID)
	if err != nil {
		return api.Item{}, err
	}
	userMessage := service.newItem(sessionID, store.ItemMessage)
	userMessage.Role = store.RoleUser
	userMessage.Text = text
	if len(attachments) > 0 {
		userMessage.Payload = encode(messagePayload{Attachments: attachments})
	}
	if err := service.addItem(ctx, userMessage); err != nil {
		service.endTurn(ctx, sessionID)
		return api.Item{}, err
	}
	if record.Title == "" && text != "" {
		service.options.Store.SetSessionTitle(ctx, sessionID, titleFrom(text))
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, turnMessage{Text: text, Attachments: attachments}, TriggerUser, userMessage.ID)
	return toAPIItem(userMessage), nil
}

func (service *Service) StartHiddenTurn(ctx context.Context, sessionID string, trigger string, text string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	current, err := service.beginTurn(ctx, sessionID)
	if err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, turnMessage{Text: text}, trigger, "")
	return nil
}

func (service *Service) IsRunning(sessionID string) bool {
	return service.isRunning(sessionID)
}

func (service *Service) Cancel(ctx context.Context, sessionID string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	service.turns.Lock()
	current := service.running[sessionID]
	service.turns.Unlock()
	if current == nil {
		return nil
	}
	harnessSessionID := current.markCancelled()
	if harnessSessionID == "" {
		return nil
	}
	return service.sessionHarness(record).Cancel(harnessSessionID)
}

func (service *Service) RecoverInterruptedTurns(ctx context.Context) error {
	sessionIDs, err := service.options.Store.SessionsWithRunningTurns(ctx)
	if err != nil {
		return err
	}
	for _, sessionID := range sessionIDs {
		records, err := service.options.Store.Items(ctx, sessionID)
		if err != nil {
			return err
		}
		for _, record := range records {
			service.failUnfinishedToolCall(ctx, record)
		}
		notice := service.newItem(sessionID, store.ItemNotice)
		notice.Text = interruptedNotice
		if err := service.addItem(ctx, notice); err != nil {
			return err
		}
		if err := service.options.Store.SetTurnRunning(ctx, sessionID, false); err != nil {
			return err
		}
	}
	return nil
}

func (service *Service) failUnfinishedToolCall(ctx context.Context, record store.Item) {
	if record.Kind != store.ItemToolCall {
		return
	}
	toolCall := decodeToolCall(record.Payload)
	if isFinished(toolCall.Status) {
		return
	}
	toolCall.Status = toolStatusFailed
	record.Payload = encode(toolCall)
	record.UpdatedAt = service.options.Now()
	service.updateItem(ctx, record)
}

func (service *Service) prepareHarnessSession(ctx context.Context, record store.Session, skipItemID string) (string, bool, string, error) {
	agent := service.sessionHarness(record)
	setup := service.setupFor(ctx, record)
	if record.HarnessSessionID != "" && !service.startsFreshAfterIdle(record) {
		if err := agent.ResumeSession(ctx, record.HarnessSessionID, setup); err == nil {
			return record.HarnessSessionID, false, "", nil
		}
	}
	harnessSessionID, err := agent.NewSession(ctx, setup)
	if err != nil {
		return "", false, "", err
	}
	if err := service.options.Store.SetHarnessSessionID(ctx, record.ID, harnessSessionID); err != nil {
		return "", false, "", err
	}
	handoff := ""
	if record.HarnessSessionID != "" {
		handoff = service.handoff(ctx, record.ID, skipItemID)
	}
	return harnessSessionID, true, handoff, nil
}

func (service *Service) newItem(sessionID string, kind store.ItemKind) store.Item {
	now := service.options.Now()
	return store.Item{ID: newID(), SessionID: sessionID, Kind: kind, CreatedAt: now, UpdatedAt: now}
}

func (service *Service) addItem(ctx context.Context, record store.Item) error {
	if err := service.options.Store.AddItem(ctx, record); err != nil {
		return err
	}
	if err := service.options.Store.TouchSession(ctx, record.SessionID, record.UpdatedAt); err != nil {
		return err
	}
	item := toAPIItem(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventItemAdded, SessionID: record.SessionID, Item: &item})
	return nil
}

func (service *Service) updateItem(ctx context.Context, record store.Item) error {
	if err := service.options.Store.UpdateItem(ctx, record); err != nil {
		return err
	}
	item := toAPIItem(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventItemUpdated, SessionID: record.SessionID, Item: &item})
	return nil
}

func (service *Service) publishSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return
	}
	changed := service.toAPISession(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventSessionChanged, SessionID: sessionID, Session: &changed})
}

func (service *Service) beginTurn(ctx context.Context, sessionID string) (*turn, error) {
	for {
		if err := service.waitForCompaction(ctx, sessionID); err != nil {
			return nil, err
		}
		current, err := service.claimTurn(ctx, sessionID)
		if !errors.Is(err, errCompacting) {
			return current, err
		}
	}
}

func (service *Service) claimTurn(ctx context.Context, sessionID string) (*turn, error) {
	service.turns.Lock()
	defer service.turns.Unlock()
	if _, busy := service.running[sessionID]; busy {
		return nil, ErrTurnRunning
	}
	if _, compacting := service.compacting[sessionID]; compacting {
		return nil, errCompacting
	}
	if err := service.options.Store.SetTurnRunning(ctx, sessionID, true); err != nil {
		return nil, err
	}
	current := newTurn(sessionID)
	service.running[sessionID] = current
	return current, nil
}

func (service *Service) endTurn(ctx context.Context, sessionID string) {
	service.turns.Lock()
	defer service.turns.Unlock()
	delete(service.running, sessionID)
	service.options.Store.SetTurnRunning(ctx, sessionID, false)
}

func (service *Service) RunningTurns() int {
	service.turns.Lock()
	defer service.turns.Unlock()
	return len(service.running)
}

func (service *Service) SetHooks(hooks Hooks) {
	service.options.Hooks = hooks
}

func (service *Service) Close() {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.closing = true
}

func (service *Service) isClosing() bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	return service.closing
}

func (service *Service) turnFor(harnessSessionID string) *turn {
	service.turns.Lock()
	defer service.turns.Unlock()
	for _, current := range service.running {
		if current.belongsTo(harnessSessionID) {
			return current
		}
	}
	return nil
}

func (service *Service) isRunning(sessionID string) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	_, busy := service.running[sessionID]
	return busy
}

func (service *Service) toAPISession(record store.Session) api.Session {
	return api.Session{
		ID:           record.ID,
		Title:        record.Title,
		Location:     record.Location,
		Cwd:          record.Cwd,
		ProjectID:    record.ProjectID,
		Branch:       record.Branch,
		BaseBranch:   record.BaseBranch,
		Harness:      record.Harness,
		Model:        record.Model,
		ModelOptions: decodeOptions(record.ModelOptions),
		Running:      service.isRunning(record.ID),
		CreatedAt:    record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:    record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func titleFrom(text string) string {
	firstLine, _, _ := strings.Cut(text, "\n")
	if utf8.RuneCountInString(firstLine) <= titleLength {
		return firstLine
	}
	return string([]rune(firstLine)[:titleLength])
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
