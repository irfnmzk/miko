package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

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
	BotMachine      func(botID string) harness.Machine
	OnPC            func(ctx context.Context, botID string) bool
	CheckSpend      func(ctx context.Context, memberID string, harnessID string) error
	Charged         func(memberID string)
	Hooks           Hooks
	AttachmentsRoot string
	PagesRoot       string
	Publisher       Publisher
	Background      func(sessionID string) []api.BackgroundCommand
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
	sideReplies     map[string]*sideReply
	turnListener    TurnListener
	toolCallRunner  ToolCallRunner
	waiters         map[string]*cardWaiter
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
		sideReplies:     map[string]*sideReply{},
		waiters:         map[string]*cardWaiter{},
	}
}

func (service *Service) SessionsOf(ctx context.Context, memberID string) ([]api.Session, error) {
	records, err := service.options.Store.SessionsVisibleTo(ctx, memberID)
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

func (service *Service) ItemPage(ctx context.Context, sessionID string, beforeID string, afterID string, aroundID string, limit int) (api.ItemPage, error) {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return api.ItemPage{}, err
	}
	page, err := service.options.Store.ItemPage(ctx, sessionID, beforeID, afterID, aroundID, limit)
	if err != nil {
		return api.ItemPage{}, err
	}
	items := make([]api.Item, 0, len(page.Items))
	for _, record := range page.Items {
		items = append(items, toAPIItem(record))
	}
	return api.ItemPage{Items: items, HasOlder: page.HasOlder, HasNewer: page.HasNewer}, nil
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
	viewerID := member.CurrentID(ctx)
	if item, answered, err := service.answerHeldCardByWriting(ctx, record, text, attachments, viewerID); answered || err != nil {
		return item, err
	}
	if current := service.runningTurn(sessionID); current != nil {
		if len(attachments) == 0 && service.canSteer(record, current, viewerID) {
			return service.steer(ctx, record, text)
		}
		if service.turnStartedBy(current) == viewerID {
			return api.Item{}, ErrTurnRunning
		}
		if len(attachments) > 0 {
			return api.Item{}, ErrTurnRunning
		}
		return service.queueUserMessage(ctx, record, text, nil, viewerID)
	}
	current, err := service.beginTurn(ctx, sessionID, viewerID)
	if errors.Is(err, ErrTurnRunning) && len(attachments) == 0 {
		current = service.runningTurn(sessionID)
		if service.canSteer(record, current, viewerID) {
			return service.steer(ctx, record, text)
		}
		if service.turnStartedBy(current) == viewerID {
			return api.Item{}, ErrTurnRunning
		}
		return service.queueUserMessage(ctx, record, text, nil, viewerID)
	}
	if err != nil {
		return api.Item{}, err
	}
	userMessage := service.newItem(sessionID, store.ItemMessage)
	userMessage.Role = store.RoleUser
	userMessage.Text = text
	userMessage.Payload = encode(messagePayload{Attachments: attachments, MemberID: viewerID})
	if err := service.addItem(ctx, userMessage); err != nil {
		service.endTurn(ctx, sessionID)
		return api.Item{}, err
	}
	skipped := service.skipCardsAnsweredByWriting(ctx, sessionID)
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, turnMessage{Text: withSkippedCards(service.senderPromptFor(ctx, record, text, viewerID), skipped), Attachments: attachments}, TriggerUser, userMessage.ID)
	return toAPIItem(userMessage), nil
}

func (service *Service) queueUserMessage(ctx context.Context, record store.Session, text string, attachments []api.Attachment, startedBy string) (api.Item, error) {
	message := service.newItem(record.ID, store.ItemMessage)
	message.Role = store.RoleUser
	message.Text = text
	message.Payload = encode(messagePayload{Attachments: attachments, MemberID: startedBy})
	if err := service.addItem(ctx, message); err != nil {
		return api.Item{}, err
	}
	skipped := service.skipCardsAnsweredByWriting(ctx, record.ID)
	service.queueContinuation(record.ID, continuation{
		trigger: TriggerUser, text: withSkippedCards(service.senderPromptFor(ctx, record, text, startedBy), skipped), startedBy: startedBy, attachments: attachments,
	})
	service.publishSession(ctx, record.ID)
	service.startQueuedContinuation(ctx, record.ID)
	return toAPIItem(message), nil
}

func (service *Service) senderPromptFor(ctx context.Context, record store.Session, text string, senderID string) string {
	if record.BotID == "" {
		return text
	}
	bot, err := service.options.Store.Bot(ctx, record.BotID)
	if err != nil || bot.OwnerID == senderID {
		return text
	}
	person, err := service.options.Store.Member(ctx, senderID)
	if err != nil || strings.TrimSpace(person.Name) == "" {
		return text
	}
	return fmt.Sprintf("%s wrote:\n%s", person.Name, text)
}

func (service *Service) StartHiddenTurn(ctx context.Context, sessionID string, trigger string, text string) error {
	return service.startHiddenTurn(ctx, sessionID, trigger, turnMessage{Text: text}, member.CurrentID(ctx))
}

func (service *Service) startHiddenTurn(ctx context.Context, sessionID string, trigger string, message turnMessage, startedBy string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	current, err := service.beginTurn(ctx, sessionID, startedBy)
	if err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, message, trigger, "")
	return nil
}

func (service *Service) turnStartedBy(current *turn) string {
	if current == nil {
		return ""
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.startedBy
}

func (service *Service) canSteer(record store.Session, current *turn, viewerID string) bool {
	return current != nil && service.CanSteer(record) && service.turnStartedBy(current) == viewerID
}

func (service *Service) IsRunning(sessionID string) bool {
	return service.isRunning(sessionID)
}

func (service *Service) IsWorking(sessionID string) bool {
	return service.isRunning(sessionID) && !service.IsWaitingOnCard(sessionID)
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
		err := agent.ResumeSession(ctx, record.HarnessSessionID, setup)
		if err == nil {
			return record.HarnessSessionID, false, "", nil
		}
		log.Printf("chat %s starts a new agent session: %v", record.ID, err)
	}
	harnessSessionID, err := agent.NewSession(ctx, setup)
	if err != nil {
		return "", false, "", err
	}
	if err := service.options.Store.SetHarnessSessionID(ctx, record.ID, harnessSessionID); err != nil {
		return "", false, "", err
	}
	return harnessSessionID, true, service.freshHandoff(ctx, record, skipItemID), nil
}

func (service *Service) freshHandoff(ctx context.Context, record store.Session, skipItemID string) string {
	if record.HandoffPending {
		handoff := service.switchHandoff(ctx, record, skipItemID)
		if err := service.options.Store.ClearHandoffPending(ctx, record.ID); err != nil {
			log.Print(err)
		}
		return handoff
	}
	if record.HarnessSessionID != "" {
		return service.handoff(ctx, record.ID, skipItemID)
	}
	return ""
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
	service.holdPostedCard(ctx, record)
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

func (service *Service) HasBackgroundCommands(sessionID string) bool {
	return len(service.backgroundOf(sessionID)) > 0
}

func (service *Service) PublishSession(ctx context.Context, sessionID string) {
	service.publishSession(ctx, sessionID)
}

func (service *Service) publishSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return
	}
	changed := service.toAPISession(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventSessionChanged, SessionID: sessionID, Session: &changed})
}

func (service *Service) beginTurn(ctx context.Context, sessionID string, startedBy string) (*turn, error) {
	payer, err := service.payerOf(ctx, sessionID, startedBy)
	if err != nil {
		return nil, err
	}
	for {
		if err := service.waitForCompaction(ctx, sessionID); err != nil {
			return nil, err
		}
		current, err := service.claimTurn(ctx, sessionID)
		if !errors.Is(err, errCompacting) {
			if current != nil {
				current.startedBy = payer
			}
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
	if current, found := service.running[sessionID]; found {
		close(current.ended)
	}
	delete(service.running, sessionID)
	service.options.Store.SetTurnRunning(ctx, sessionID, false)
}

func (service *Service) RunningTurns() int {
	service.turns.Lock()
	defer service.turns.Unlock()
	working := 0
	for _, current := range service.running {
		if !current.isWaitingOnCard() {
			working++
		}
	}
	return working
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
		Harness:      record.Harness,
		Model:        record.Model,
		ModelOptions: decodeOptions(record.ModelOptions),
		Running:      service.IsWorking(record.ID),
		CanSteer:     service.CanSteer(record),
		Background:   service.backgroundOf(record.ID),
		CreatedAt:    record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:    record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) backgroundOf(sessionID string) []api.BackgroundCommand {
	if service.options.Background == nil {
		return []api.BackgroundCommand{}
	}
	return service.options.Background(sessionID)
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
