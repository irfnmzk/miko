package thread

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/inbox"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/worktree"
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	Sessions  *session.Service
	Publisher Publisher
	Worktrees *worktree.Service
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
