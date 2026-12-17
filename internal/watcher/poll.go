package watcher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	failuresBeforePause = 10
	wakesPerDay         = 20
)

func (service *Service) check(ctx context.Context, watcher store.Watcher) {
	result, err := service.options.Call(ctx, watcher.BotID, watcher.Tool, json.RawMessage(watcher.Arguments))
	if err != nil {
		service.recordFailure(ctx, watcher, err)
		return
	}
	items, err := filterOf(watcher).Extract(result)
	if err != nil {
		service.recordFailure(ctx, watcher, err)
		return
	}
	seen := DecodeSeen(watcher.Seen)
	events := Compare(seen, items, filterOf(watcher).Watch)
	watcher.Seen = EncodeSeen(Remember(seen, items))
	watcher.Failures = 0
	watcher.LastError = ""
	watcher.LastCheckedAt = service.options.Now()
	if err := service.save(ctx, watcher); err != nil || events.Count() == 0 {
		return
	}
	if service.wokeTooOften(ctx, watcher) {
		service.pauseWithNotice(ctx, watcher, fmt.Sprintf("it woke you %d times in a day; make items, key or watch stricter so it wakes you only for what matters", wakesPerDay))
		return
	}
	service.wake(ctx, watcher, events)
}

func (service *Service) recordFailure(ctx context.Context, watcher store.Watcher, err error) {
	watcher.Failures++
	watcher.LastError = err.Error()
	watcher.LastCheckedAt = service.options.Now()
	if watcher.Failures >= failuresBeforePause {
		service.save(ctx, watcher)
		service.pauseWithNotice(ctx, watcher, fmt.Sprintf("it failed %d times in a row: %s", failuresBeforePause, err.Error()))
		return
	}
	service.save(ctx, watcher)
}

func (service *Service) wokeTooOften(ctx context.Context, watcher store.Watcher) bool {
	since := service.options.Now().Add(-24 * time.Hour)
	count, err := service.options.Store.CountWatcherWakesSince(ctx, watcher.ID, since)
	return err == nil && count >= wakesPerDay
}

func (service *Service) pauseWithNotice(ctx context.Context, watcher store.Watcher, reason string) {
	if err := service.options.Store.PauseWatcher(ctx, watcher.ID, reason); err != nil {
		return
	}
	service.publish(ctx, watcher.BotID)
	now := service.options.Now()
	service.options.Store.CreateWatcherRun(ctx, store.WatcherRun{
		ID:          newID(),
		WatcherID:   watcher.ID,
		BotID:       watcher.BotID,
		WatcherName: watcher.Name,
		Status:      store.RunPaused,
		Result:      reason,
		StartedAt:   now,
		FinishedAt:  now,
	})
	service.noticeInChat(ctx, watcher, "Watcher "+watcher.Name+" paused: "+reason+".")
}

func (service *Service) save(ctx context.Context, watcher store.Watcher) error {
	if err := service.options.Store.SaveWatcherCheck(ctx, watcher); err != nil {
		return err
	}
	service.publish(ctx, watcher.BotID)
	return nil
}

func (service *Service) noticeInChat(ctx context.Context, watcher store.Watcher, text string) {
	bot, err := service.options.Store.Bot(ctx, watcher.BotID)
	if err != nil {
		return
	}
	service.options.Sessions.AddNotice(ctx, bot.SessionID, text)
}
