package routine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	earlierRunCount = 3
	ResultBytes     = 1 << 10
)

func (service *Service) runPrompt(ctx context.Context, routine store.Routine, lateBy time.Duration) string {
	var builder strings.Builder
	builder.WriteString("<miko_routine>\n")
	fmt.Fprintf(&builder, "This is a run of your routine %q. Schedule: %s.\n", routine.Name, service.Describe(routine))
	if lateBy > 0 {
		fmt.Fprintf(&builder, "It is %s late because miko was not running at the scheduled time.\n", describeDelay(lateBy))
	}
	builder.WriteString("\nInstructions:\n" + routine.Instructions + "\n")
	builder.WriteString(service.earlierResults(ctx, routine.ID))
	builder.WriteString(BackgroundRules)
	builder.WriteString("Do not change or delete this routine unless its instructions say so.\n")
	builder.WriteString("</miko_routine>\n")
	return builder.String()
}

const BackgroundRules = "\nNobody watches this run, and nothing you write here reaches the user. When there is something the user should know or your main chat should act on, send it with message_main_chat: the news itself, with file paths, ::miko-page lines and links. Start with what needs the user (a decision, an action, a problem), then at most three new points; leave out your steps and checks that found nothing, unless the instructions ask for a full report. When there is nothing new, send nothing. End with one short line of what you found; it is kept as this run's result for your next runs.\n"

func (service *Service) earlierResults(ctx context.Context, routineID string) string {
	runs, err := service.options.Store.RecentRuns(ctx, routineID, earlierRunCount)
	if err != nil || len(runs) == 0 {
		return ""
	}
	lines := []string{}
	for index := len(runs) - 1; index >= 0; index-- {
		lines = append(lines, "- "+service.RunSummary(runs[index]))
	}
	return "\nYour last results of this routine, oldest first:\n" + strings.Join(lines, "\n") + "\n"
}

func (service *Service) RunSummary(run store.RoutineRun) string {
	when := run.StartedAt.In(service.options.Location).Format("Mon 2 Jan 15:04")
	switch run.Status {
	case store.RunQuiet:
		return when + ": nothing new"
	case store.RunFailed:
		return when + ": failed: " + Shorten(run.Result, ResultBytes)
	}
	return when + ReportedMark(run.Reported) + ": " + Shorten(run.Result, ResultBytes)
}

func ReportedMark(reported bool) string {
	if reported {
		return " (messaged your main chat)"
	}
	return ""
}

func describeDelay(delay time.Duration) string {
	if delay >= time.Hour {
		return fmt.Sprintf("%d h %d min", int(delay.Hours()), int(delay.Minutes())%60)
	}
	return fmt.Sprintf("%d min", int(delay.Minutes()))
}

func Shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && !isRuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "…"
}

func isRuneStart(value byte) bool {
	return value&0xC0 != 0x80
}
