package bot

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/watcher"
)

func (service *Service) watchersText(ctx context.Context, botID string) string {
	if service.options.Watchers == nil {
		return ""
	}
	watchers, err := service.options.Watchers.Watchers(ctx, botID)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	for _, each := range watchers {
		fmt.Fprintf(&builder, "- %s (%s, %s): %s\n", each.Name, watcherState(service.options.Watchers, each), each.Tool, routine.Shorten(each.Instruction, routineInstructionsInPrompt))
	}
	return builder.String()
}

func watcherState(watchers *watcher.Service, each store.Watcher) string {
	state := watchers.Describe(each)
	if each.Paused && each.PausedReason != "" {
		return state + ", paused by miko because " + each.PausedReason
	}
	if each.Paused {
		return state + ", paused"
	}
	return state
}

func (service *Service) watcherUpdates(ctx context.Context, botID string) string {
	if service.options.Watchers == nil {
		return ""
	}
	return service.options.Watchers.TakeChatUpdates(ctx, botID)
}
