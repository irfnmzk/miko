package thread

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	watchInterval = time.Minute
	turnLimit     = 2 * time.Hour
	day           = 24 * time.Hour
)

func (service *Service) Watch(ctx context.Context) {
	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.Check(ctx)
		}
	}
}

func (service *Service) Check(ctx context.Context) {
	service.closeStaleWaiting(ctx)
	service.stopLongTurns(ctx)
}

func (service *Service) closeStaleWaiting(ctx context.Context) {
	tasks, err := service.options.Store.WorkingBotTasks(ctx)
	if err != nil {
		return
	}
	now := service.options.Now()
	for _, task := range tasks {
		if service.StateOf(ctx, task) != api.TaskNeedsYou {
			continue
		}
		settings, err := service.options.Store.ThreadSettings(ctx, task.BotID)
		if err != nil || settings.CloseWaitingDays <= 0 {
			continue
		}
		if now.Sub(task.UpdatedAt) >= time.Duration(settings.CloseWaitingDays)*day {
			service.close(ctx, task, store.TaskDone, api.ThreadEventClosed)
		}
	}
}

func (service *Service) stopLongTurns(ctx context.Context) {
	for _, sessionID := range service.longTurns() {
		service.options.Sessions.Cancel(ctx, sessionID)
	}
}

func (service *Service) longTurns() []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	now := service.options.Now()
	long := []string{}
	for sessionID, started := range service.turnStarts {
		if now.Sub(started) >= turnLimit {
			long = append(long, sessionID)
		}
	}
	return long
}
