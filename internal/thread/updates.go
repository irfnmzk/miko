package thread

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	nudgeAfter         = 30 * 24 * time.Hour
	summaryLineLength  = 300
	updatesHeader      = "Thread updates since your last turn:\n"
	leftoverFolderLine = "- %s (%s) was finished over 30 days ago and its folder is still on your computer; clean it up with clean_up_thread once you no longer need it\n"
)

func (service *Service) TakeUpdates(ctx context.Context, botID string) string {
	var builder strings.Builder
	threads, err := service.options.Store.UnreportedThreads(ctx, botID)
	if err == nil {
		for _, thread := range threads {
			if thread.Title == UntitledThread {
				continue
			}
			builder.WriteString(updateLine(thread))
			service.options.Store.MarkThreadReported(ctx, thread.ID, thread.State)
		}
	}
	builder.WriteString(service.leftoverFolders(ctx, botID))
	if builder.Len() == 0 {
		return ""
	}
	return updatesHeader + builder.String()
}

func updateLine(thread store.Thread) string {
	switch thread.State {
	case store.ThreadOpen:
		return fmt.Sprintf("- %s (%s) is open: the user started it or reopened it\n", thread.Title, thread.ID)
	case store.ThreadReady:
		return fmt.Sprintf("- %s (%s) is ready for the user: %s\n", thread.Title, thread.ID, shorten(thread.Summary, summaryLineLength))
	case store.ThreadFinished:
		return fmt.Sprintf("- %s (%s) was finished by the user; clean it up with clean_up_thread when its folder is no longer needed\n", thread.Title, thread.ID)
	}
	return ""
}

func (service *Service) leftoverFolders(ctx context.Context, botID string) string {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	now := service.options.Now()
	for _, thread := range threads {
		if thread.State != store.ThreadFinished || !thread.NudgedAt.IsZero() || now.Sub(thread.FinishedAt) < nudgeAfter {
			continue
		}
		thread.NudgedAt = now
		if service.options.Store.UpdateThread(ctx, thread) == nil {
			fmt.Fprintf(&builder, leftoverFolderLine, thread.Title, thread.ID)
		}
	}
	return builder.String()
}

func (service *Service) Overview(ctx context.Context, botID string) string {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return ""
	}
	var builder strings.Builder
	for _, thread := range threads {
		if thread.State == store.ThreadCleaned {
			continue
		}
		fmt.Fprintf(&builder, "- %s · %s · %s\n", thread.ID, thread.Title, service.stateLabel(thread))
	}
	return builder.String()
}

func (service *Service) stateLabel(thread store.Thread) string {
	if thread.State == store.ThreadOpen && service.options.Sessions.IsRunning(thread.SessionID) {
		return "working"
	}
	switch thread.State {
	case store.ThreadOpen:
		return "open, waiting for the user"
	case store.ThreadReady:
		return "ready for the user"
	}
	return "finished"
}

func shorten(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}
