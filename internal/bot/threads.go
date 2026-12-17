package bot

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const startedByBot = "bot"

func (service *Service) threadSettings(ctx context.Context, botID string) api.ThreadSettings {
	if service.options.Threads == nil {
		return api.ThreadSettings{}
	}
	return service.options.Threads.Settings(ctx, botID)
}

func (service *Service) saveThreadSettings(ctx context.Context, botID string, settings api.ThreadSettings) error {
	if service.options.Threads == nil {
		return errThreadsUnavailable
	}
	return service.options.Threads.SaveSettings(ctx, botID, settings)
}

func (service *Service) threadRunning(ctx context.Context, botID string) bool {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return false
	}
	for _, record := range threads {
		if !record.Cleaned() && service.options.Sessions.IsRunning(record.SessionID) {
			return true
		}
	}
	return false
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

func (service *Service) threadUpdates(ctx context.Context, botID string) string {
	if service.options.Threads == nil {
		return ""
	}
	return service.options.Threads.TakeUpdates(ctx, botID)
}

func (service *Service) RunInHome(ctx context.Context, botID string, line string) (string, error) {
	return service.runInHome(ctx, botID, line)
}

func (service *Service) WorkingHome(botID string) string {
	return service.workingHome(botID)
}

func isUserInput(trigger string) bool {
	return trigger == session.TriggerUser || trigger == session.TriggerCardAnswered
}
