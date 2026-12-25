package bot

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/store"
)

const startedByBot = "bot"

func (service *Service) threadRunning(ctx context.Context, botID string) bool {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return false
	}
	for _, record := range threads {
		if !record.Cleaned() && service.options.Sessions.IsWorking(record.SessionID) {
			return true
		}
	}
	return false
}

func (service *Service) stopThreads(ctx context.Context, botID string) error {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return fmt.Errorf("list threads of bot %s: %w", botID, err)
	}
	for _, record := range threads {
		if record.Cleaned() || !service.options.Sessions.IsWorking(record.SessionID) {
			continue
		}
		if err := service.options.Sessions.Cancel(ctx, record.SessionID); err != nil {
			return fmt.Errorf("stop thread of bot %s: %w", botID, err)
		}
	}
	return nil
}

func (service *Service) threadOfSession(ctx context.Context, sessionID string) (store.Thread, bool) {
	if service.options.Threads == nil {
		return store.Thread{}, false
	}
	return service.options.Threads.OfSession(ctx, sessionID)
}

func (service *Service) publishTasks(ctx context.Context, botID string) {
	if service.options.Threads != nil {
		service.options.Threads.Publish(ctx, botID)
	}
}

func (service *Service) WorkingHome(botID string) string {
	return service.workingHome(botID)
}
