package thread

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"path"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/inbox"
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
	RunInHome func(ctx context.Context, botID string, line string, windowsLine string) (string, error)
	Inbox     *inbox.Service
	Now       func() time.Time
	TaskDone  func(ctx context.Context, task store.BotTask, thread store.Thread)
}

type Service struct {
	options Options
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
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

func (service *Service) save(ctx context.Context, thread store.Thread) error {
	thread.UpdatedAt = service.options.Now()
	return service.options.Store.UpdateThread(ctx, thread)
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
