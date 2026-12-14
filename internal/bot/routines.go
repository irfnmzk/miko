package bot

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/routine"
)

const routineInstructionsInPrompt = 300

func (service *Service) routinesText(ctx context.Context, botID string) string {
	if service.options.Routines == nil {
		return ""
	}
	routines, err := service.options.Routines.Routines(ctx, botID)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	for _, each := range routines {
		state := service.options.Routines.Describe(each)
		if each.Paused {
			state += ", paused"
		}
		fmt.Fprintf(&builder, "- %s (%s): %s\n", each.Name, state, routine.Shorten(each.Instructions, routineInstructionsInPrompt))
	}
	return builder.String()
}

func (service *Service) routineUpdates(ctx context.Context, botID string) string {
	if service.options.Routines == nil {
		return ""
	}
	return service.options.Routines.TakeChatUpdates(ctx, botID)
}
