package routine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	recentChatMessages = 10
	recentChatBytes    = 4 << 10
	chatMessageBytes   = 600
	earlierRunCount    = 3
	ResultBytes        = 1 << 10
)

func (service *Service) runPrompt(ctx context.Context, routine store.Routine, chatSessionID string, lateBy time.Duration) string {
	var builder strings.Builder
	builder.WriteString("<miko_routine>\n")
	fmt.Fprintf(&builder, "You are running your routine %q on your own, outside the chat. The user is not watching this run.\n", routine.Name)
	fmt.Fprintf(&builder, "Schedule: %s.\n", service.Describe(routine))
	if lateBy > 0 {
		fmt.Fprintf(&builder, "This run is %s late because miko was not running at the scheduled time.\n", describeDelay(lateBy))
	}
	builder.WriteString("\nInstructions:\n" + routine.Instructions + "\n")
	builder.WriteString(RecentChat(ctx, service.options.Sessions, chatSessionID))
	builder.WriteString(service.earlierResults(ctx, routine.ID))
	builder.WriteString("\nWhen you finish, reply with only what the user should read in your chat; keep it short. ")
	builder.WriteString("If there is nothing new worth telling them, reply exactly " + QuietMarker + ". ")
	builder.WriteString("Do not change or delete this routine unless its instructions say so.\n")
	builder.WriteString("</miko_routine>\n")
	return builder.String()
}

func RecentChat(ctx context.Context, sessions *session.Service, chatSessionID string) string {
	items, err := sessions.Items(ctx, chatSessionID)
	if err != nil {
		return ""
	}
	lines := []string{}
	size := 0
	for index := len(items) - 1; index >= 0 && len(lines) < recentChatMessages; index-- {
		line := chatLine(items[index])
		if line == "" {
			continue
		}
		if size+len(line) > recentChatBytes {
			break
		}
		size += len(line)
		lines = append([]string{line}, lines...)
	}
	if len(lines) == 0 {
		return ""
	}
	return "\nRecent messages in your chat, oldest first:\n" + strings.Join(lines, "\n") + "\n"
}

func chatLine(item api.Item) string {
	if item.Kind != api.ItemMessage || strings.TrimSpace(item.Text) == "" {
		return ""
	}
	speaker := "You"
	if item.Role == "user" {
		speaker = "User"
	}
	if item.Routine != "" {
		speaker = "You (routine " + item.Routine + ")"
	}
	if item.Watcher != "" {
		speaker = "You (watcher " + item.Watcher + ")"
	}
	return speaker + ": " + Shorten(item.Text, chatMessageBytes)
}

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
	return when + ": " + Shorten(run.Result, ResultBytes)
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
