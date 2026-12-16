package watcher

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	tickInterval      = 20 * time.Second
	interruptedResult = "miko stopped while this run was going"
)

func (service *Service) Run(ctx context.Context) {
	service.options.Store.FailRunningWatcherRuns(ctx, interruptedResult, service.options.Now())
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		service.tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) tick(ctx context.Context) {
	watchers, err := service.options.Store.ActiveWatchers(ctx)
	if err != nil {
		return
	}
	now := service.options.Now()
	for _, watcher := range watchers {
		if watcher.NextCheckAt.After(now) || service.isBusy(watcher.ID) {
			continue
		}
		service.startDue(ctx, watcher, now)
	}
}

func (service *Service) startDue(ctx context.Context, watcher store.Watcher, now time.Time) {
	window := DecodeWindow(watcher.Window)
	if !window.Contains(now, service.options.Location) {
		service.options.Store.ScheduleWatcher(ctx, watcher.ID, window.NextOpen(now, service.options.Location))
		return
	}
	if err := service.options.Store.ScheduleWatcher(ctx, watcher.ID, service.nextCheck(watcher, now)); err != nil {
		return
	}
	if !service.claim(watcher.ID) {
		return
	}
	go func() {
		defer service.release(watcher.ID)
		service.check(context.WithoutCancel(ctx), watcher)
	}()
}

func (service *Service) claim(watcherID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.busy[watcherID] {
		return false
	}
	service.busy[watcherID] = true
	return true
}

func (service *Service) release(watcherID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.busy, watcherID)
}

func (service *Service) isBusy(watcherID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.busy[watcherID]
}
