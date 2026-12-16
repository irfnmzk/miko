package watcher

import (
	"context"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) List(ctx context.Context, botID string) ([]api.Watcher, error) {
	watchers, err := service.Watchers(ctx, botID)
	if err != nil {
		return nil, err
	}
	listed := make([]api.Watcher, 0, len(watchers))
	for _, watcher := range watchers {
		listed = append(listed, service.ToAPI(watcher))
	}
	return listed, nil
}

func (service *Service) ToAPI(watcher store.Watcher) api.Watcher {
	converted := api.Watcher{
		ID:           watcher.ID,
		BotID:        watcher.BotID,
		Name:         watcher.Name,
		Tool:         watcher.Tool,
		Instruction:  watcher.Instruction,
		Schedule:     service.Describe(watcher),
		Paused:       watcher.Paused,
		PausedReason: watcher.PausedReason,
		LastError:    watcher.LastError,
	}
	if !watcher.LastCheckedAt.IsZero() {
		converted.LastCheckedAt = watcher.LastCheckedAt.UTC().Format(time.RFC3339Nano)
	}
	if !watcher.NextCheckAt.IsZero() && !watcher.Paused {
		converted.NextCheckAt = watcher.NextCheckAt.UTC().Format(time.RFC3339Nano)
		converted.Sleeping = !DecodeWindow(watcher.Window).Contains(service.options.Now(), service.options.Location)
	}
	return converted
}

func (service *Service) RecentResults(ctx context.Context, watcherID string, count int) []string {
	runs, err := service.options.Store.RecentWatcherRuns(ctx, watcherID, count)
	if err != nil {
		return nil
	}
	results := make([]string, 0, len(runs))
	for _, run := range runs {
		results = append(results, service.RunSummary(run))
	}
	return results
}

func (service *Service) TakeChatUpdates(ctx context.Context, botID string) string {
	runs, err := service.options.Store.UndeliveredWatcherRuns(ctx, botID)
	if err != nil || len(runs) == 0 {
		return ""
	}
	lines := make([]string, 0, len(runs))
	ids := make([]string, 0, len(runs))
	for _, run := range runs {
		lines = append(lines, "- "+run.WatcherName+", "+service.RunSummary(run))
		ids = append(ids, run.ID)
	}
	if err := service.options.Store.MarkWatcherRunsDelivered(ctx, ids); err != nil {
		return ""
	}
	return "Watcher results since your last turn (the posted ones are also in the chat):\n" + strings.Join(lines, "\n") + "\n"
}
