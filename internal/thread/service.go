package thread

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	Sessions  *session.Service
	Publisher Publisher
	Home      func(botID string) string
	RunInHome func(ctx context.Context, botID string, line string) (string, error)
	Now       func() time.Time
}

type Service struct {
	options    Options
	mutex      sync.Mutex
	turnStarts map[string]time.Time
	exchanges  map[string]int
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, turnStarts: map[string]time.Time{}, exchanges: map[string]int{}}
}

func (service *Service) List(ctx context.Context, botID string) ([]api.Thread, error) {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return nil, err
	}
	listed := make([]api.Thread, 0, len(threads))
	for _, thread := range threads {
		listed = append(listed, service.ToAPI(thread))
	}
	return listed, nil
}

func (service *Service) ToAPI(thread store.Thread) api.Thread {
	return api.Thread{
		ID:         thread.ID,
		BotID:      thread.BotID,
		SessionID:  thread.SessionID,
		Title:      thread.Title,
		State:      api.ThreadState(thread.State),
		Running:    service.options.Sessions.IsRunning(thread.SessionID),
		Summary:    thread.Summary,
		StartedBy:  thread.StartedBy,
		CreatedAt:  formatTime(thread.CreatedAt),
		ReadyAt:    formatTime(thread.ReadyAt),
		FinishedAt: formatTime(thread.FinishedAt),
	}
}

func (service *Service) OfSession(ctx context.Context, sessionID string) (store.Thread, bool) {
	thread, err := service.options.Store.ThreadOfSession(ctx, sessionID)
	return thread, err == nil
}

func (service *Service) FolderOfSession(ctx context.Context, record store.Session) string {
	thread, found := service.OfSession(ctx, record.ID)
	if !found {
		return ""
	}
	return service.Folder(thread.BotID, thread.ID)
}

func (service *Service) Folder(botID string, threadID string) string {
	return path.Join(service.options.Home(botID), "threads", threadID)
}

func (service *Service) ofBot(ctx context.Context, botID string, threadID string) (store.Thread, error) {
	thread, err := service.options.Store.Thread(ctx, threadID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && thread.BotID != botID) {
		return store.Thread{}, errors.New("you have no thread with that id; list_threads shows them")
	}
	return thread, err
}

func (service *Service) save(ctx context.Context, thread store.Thread) error {
	thread.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateThread(ctx, thread); err != nil {
		return err
	}
	service.Publish(ctx, thread.BotID)
	return nil
}

func (service *Service) Publish(ctx context.Context, botID string) {
	listed, err := service.List(ctx, botID)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventThreadsChanged, BotID: botID, Threads: listed})
}

func formatTime(moment time.Time) string {
	if moment.IsZero() {
		return ""
	}
	return moment.UTC().Format(time.RFC3339Nano)
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
