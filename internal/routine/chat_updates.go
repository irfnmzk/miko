package routine

import (
	"context"
	"strings"
)

func (service *Service) TakeChatUpdates(ctx context.Context, botID string) string {
	runs, err := service.options.Store.UndeliveredRuns(ctx, botID)
	if err != nil || len(runs) == 0 {
		return ""
	}
	lines := make([]string, 0, len(runs))
	ids := make([]string, 0, len(runs))
	for _, run := range runs {
		lines = append(lines, "- "+run.RoutineName+", "+service.RunSummary(run))
		ids = append(ids, run.ID)
	}
	if err := service.options.Store.MarkRunsDelivered(ctx, ids); err != nil {
		return ""
	}
	return "Routine results since your last turn (the posted ones are also in the chat):\n" + strings.Join(lines, "\n") + "\n"
}
