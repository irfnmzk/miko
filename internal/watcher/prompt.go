package watcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	shownEvents      = 20
	eventBytes       = 600
	eventsBytes      = 12 << 10
	wholeResultBytes = 4 << 10
	earlierRunCount  = 3
)

func (service *Service) wakePrompt(ctx context.Context, watcher store.Watcher, events Events, chatSessionID string) string {
	var builder strings.Builder
	builder.WriteString("<miko_watcher>\n")
	fmt.Fprintf(&builder, "Your watcher %q saw something change, so you were woken on your own, outside the chat. The user is not watching this run.\n", watcher.Name)
	fmt.Fprintf(&builder, "It calls %s %s.\n", watcher.Tool, service.Describe(watcher))
	builder.WriteString("\nInstruction:\n" + watcher.Instruction + "\n\n")
	builder.WriteString(describeEvents(filterOf(watcher), events))
	builder.WriteString(routine.RecentChat(ctx, service.options.Sessions, chatSessionID))
	builder.WriteString(service.earlierResults(ctx, watcher.ID))
	builder.WriteString("\nWhen you finish, reply with only what the user should read in your chat; keep it short. ")
	builder.WriteString("If nothing here is worth telling them, reply exactly " + routine.QuietMarker + ". ")
	builder.WriteString("If this watcher wakes you for things that do not matter, make it stricter with update_watcher. ")
	builder.WriteString("Do not delete it unless the work it serves is over.\n")
	builder.WriteString("</miko_watcher>\n")
	return builder.String()
}

func describeEvents(filter Filter, events Events) string {
	if filter.watchesWholeResult() && len(events.Changed) > 0 {
		return "The result changed. It now reads:\n" + routine.Shorten(events.Changed[0].Item.Body, wholeResultBytes) + "\n"
	}
	lines := []string{}
	for _, item := range events.New {
		lines = append(lines, "- new: "+routine.Shorten(item.Body, eventBytes))
	}
	for _, changed := range events.Changed {
		lines = append(lines, "- changed "+changed.Item.Key+" ("+describeFields(changed.Fields)+"): "+routine.Shorten(changed.Item.Body, eventBytes))
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "What changed (%d new, %d changed):\n", len(events.New), len(events.Changed))
	shown := 0
	for _, line := range lines {
		if shown == shownEvents || builder.Len()+len(line) > eventsBytes {
			break
		}
		builder.WriteString(line + "\n")
		shown++
	}
	if shown < len(lines) {
		fmt.Fprintf(&builder, "…and %d more not shown; call the tool yourself to see them.\n", len(lines)-shown)
	}
	return builder.String()
}

func describeFields(fields []FieldChange) string {
	parts := []string{}
	for _, field := range fields {
		parts = append(parts, fmt.Sprintf("%s: %s → %s", field.Field, emptyAsNone(field.Before), emptyAsNone(field.After)))
	}
	return strings.Join(parts, ", ")
}

func emptyAsNone(value string) string {
	if value == "" {
		return "(none)"
	}
	return routine.Shorten(value, 120)
}

func (service *Service) earlierResults(ctx context.Context, watcherID string) string {
	runs, err := service.options.Store.RecentWatcherRuns(ctx, watcherID, earlierRunCount)
	if err != nil || len(runs) == 0 {
		return ""
	}
	lines := []string{}
	for index := len(runs) - 1; index >= 0; index-- {
		lines = append(lines, "- "+service.RunSummary(runs[index]))
	}
	return "\nYour last results of this watcher, oldest first:\n" + strings.Join(lines, "\n") + "\n"
}

func (service *Service) RunSummary(run store.WatcherRun) string {
	when := run.StartedAt.In(service.options.Location).Format("Mon 2 Jan 15:04")
	switch run.Status {
	case store.RunQuiet:
		return when + ": nothing worth telling"
	case store.RunFailed:
		return when + ": failed: " + routine.Shorten(run.Result, routine.ResultBytes)
	case store.RunPaused:
		return when + ": paused, because " + routine.Shorten(run.Result, routine.ResultBytes)
	}
	return when + ": " + routine.Shorten(run.Result, routine.ResultBytes)
}

func (service *Service) Describe(watcher store.Watcher) string {
	text := "every " + describeInterval(watcher.Every)
	if window := DecodeWindow(watcher.Window); !window.IsAlways() {
		text += ", " + window.Describe()
	}
	return text
}

func describeInterval(interval time.Duration) string {
	if interval%time.Hour == 0 {
		return fmt.Sprintf("%d h", int(interval.Hours()))
	}
	return fmt.Sprintf("%d min", int(interval.Minutes()))
}
