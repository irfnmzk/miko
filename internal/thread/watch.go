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
	service.closeStaleReady(ctx)
	service.stopLongTurns(ctx)
}

func (service *Service) closeStaleReady(ctx context.Context) {
	threads, err := service.options.Store.ThreadsInState(ctx, store.ThreadReady)
	if err != nil {
		return
	}
	now := service.options.Now()
	for _, thread := range threads {
		settings, err := service.options.Store.ThreadSettings(ctx, thread.BotID)
		if err != nil || settings.CloseReadyDays <= 0 {
			continue
		}
		if now.Sub(thread.ReadyAt) >= time.Duration(settings.CloseReadyDays)*day {
			service.finish(ctx, thread, api.ThreadEventClosed)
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
