package session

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
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	LocationScratch = "scratch"
	titleLength     = 60
)

var (
	ErrTurnRunning = errors.New("a turn is already running in this session")
	ErrEmptyText   = errors.New("message text is empty")
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store       *store.Store
	Harness     harness.Harness
	Publisher   Publisher
	ScratchRoot string
	Now         func() time.Time
}

type Service struct {
	options Options
	turns   sync.Mutex
	running map[string]*turn
}

type turn struct {
	sessionID        string
	harnessSessionID string
	reply            strings.Builder
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, running: map[string]*turn{}}
}

func (service *Service) CreateScratchSession(ctx context.Context) (api.Session, error) {
	id := newID()
	cwd := filepath.Join(service.options.ScratchRoot, id)
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		return api.Session{}, fmt.Errorf("create scratch folder: %w", err)
	}
	now := service.options.Now()
	record := store.Session{ID: id, Location: LocationScratch, Cwd: cwd, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return api.Session{}, err
	}
	created := service.toAPISession(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventSessionChanged, SessionID: id, Session: &created})
	return created, nil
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

func (service *Service) Messages(ctx context.Context, sessionID string) ([]api.Message, error) {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return nil, err
	}
	records, err := service.options.Store.Messages(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	messages := make([]api.Message, 0, len(records))
	for _, record := range records {
		messages = append(messages, toAPIMessage(record))
	}
	return messages, nil
}

func (service *Service) SendMessage(ctx context.Context, sessionID string, text string) (api.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return api.Message{}, ErrEmptyText
	}
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return api.Message{}, err
	}
	current, err := service.beginTurn(sessionID)
	if err != nil {
		return api.Message{}, err
	}
	userMessage, err := service.saveMessage(ctx, sessionID, store.RoleUser, text)
	if err != nil {
		service.endTurn(sessionID)
		return api.Message{}, err
	}
	if record.Title == "" {
		service.options.Store.SetSessionTitle(ctx, sessionID, titleFrom(text))
	}
	service.publishSession(ctx, sessionID)
	go service.runTurn(record, current, text)
	return userMessage, nil
}

func (service *Service) HandleHarnessEvent(event harness.Event) {
	if event.Kind != harness.EventTextDelta {
		return
	}
	current := service.turnFor(event.HarnessSessionID)
	if current == nil {
		return
	}
	service.turns.Lock()
	current.reply.WriteString(event.Text)
	service.turns.Unlock()
	service.options.Publisher.Publish(api.Event{Type: api.EventMessageDelta, SessionID: current.sessionID, Text: event.Text})
}

func (service *Service) runTurn(record store.Session, current *turn, text string) {
	ctx := context.Background()
	defer func() {
		service.endTurn(record.ID)
		service.publishSession(ctx, record.ID)
	}()
	harnessSessionID, err := service.prepareHarnessSession(ctx, record)
	if err != nil {
		service.failTurn(record.ID, err)
		return
	}
	service.turns.Lock()
	current.harnessSessionID = harnessSessionID
	service.turns.Unlock()
	promptErr := service.options.Harness.Prompt(ctx, harnessSessionID, text)
	service.turns.Lock()
	reply := current.reply.String()
	service.turns.Unlock()
	if reply != "" {
		if _, err := service.saveMessage(ctx, record.ID, store.RoleAssistant, reply); err != nil {
			service.failTurn(record.ID, err)
			return
		}
	}
	if promptErr != nil {
		service.failTurn(record.ID, promptErr)
	}
}

func (service *Service) prepareHarnessSession(ctx context.Context, record store.Session) (string, error) {
	if record.HarnessSessionID != "" {
		return record.HarnessSessionID, service.options.Harness.ResumeSession(ctx, record.HarnessSessionID, record.Cwd)
	}
	harnessSessionID, err := service.options.Harness.NewSession(ctx, record.Cwd)
	if err != nil {
		return "", err
	}
	if err := service.options.Store.SetHarnessSessionID(ctx, record.ID, harnessSessionID); err != nil {
		return "", err
	}
	return harnessSessionID, nil
}

func (service *Service) saveMessage(ctx context.Context, sessionID string, role store.Role, text string) (api.Message, error) {
	now := service.options.Now()
	record := store.Message{ID: newID(), SessionID: sessionID, Role: role, Text: text, CreatedAt: now}
	if err := service.options.Store.AddMessage(ctx, record); err != nil {
		return api.Message{}, err
	}
	if err := service.options.Store.TouchSession(ctx, sessionID, now); err != nil {
		return api.Message{}, err
	}
	message := toAPIMessage(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventMessageAdded, SessionID: sessionID, Message: &message})
	return message, nil
}

func (service *Service) failTurn(sessionID string, err error) {
	service.options.Publisher.Publish(api.Event{Type: api.EventTurnFailed, SessionID: sessionID, Error: err.Error()})
}

func (service *Service) publishSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return
	}
	changed := service.toAPISession(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventSessionChanged, SessionID: sessionID, Session: &changed})
}

func (service *Service) beginTurn(sessionID string) (*turn, error) {
	service.turns.Lock()
	defer service.turns.Unlock()
	if _, busy := service.running[sessionID]; busy {
		return nil, ErrTurnRunning
	}
	current := &turn{sessionID: sessionID}
	service.running[sessionID] = current
	return current, nil
}

func (service *Service) endTurn(sessionID string) {
	service.turns.Lock()
	defer service.turns.Unlock()
	delete(service.running, sessionID)
}

func (service *Service) turnFor(harnessSessionID string) *turn {
	service.turns.Lock()
	defer service.turns.Unlock()
	for _, current := range service.running {
		if current.harnessSessionID == harnessSessionID {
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
		ID:        record.ID,
		Title:     record.Title,
		Location:  record.Location,
		Cwd:       record.Cwd,
		Running:   service.isRunning(record.ID),
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt: record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func toAPIMessage(record store.Message) api.Message {
	return api.Message{
		ID:        record.ID,
		SessionID: record.SessionID,
		Role:      string(record.Role),
		Text:      record.Text,
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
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
