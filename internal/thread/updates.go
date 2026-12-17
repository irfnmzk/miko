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
	updatesHeader      = "Thread updates since your last turn:\n"
	leftoverFolderLine = "- %s (task %s) was finished over 30 days ago and its thread folder is still on your computer; clean it up with clean_up_thread once you no longer need it\n"
)

func (service *Service) TakeUpdates(ctx context.Context, botID string) string {
	var builder strings.Builder
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return ""
	}
	for _, thread := range threads {
		builder.WriteString(service.takeUpdate(ctx, thread))
	}
	builder.WriteString(service.leftoverFolders(ctx, threads))
	if builder.Len() == 0 {
		return ""
	}
	return updatesHeader + builder.String()
}

func (service *Service) takeUpdate(ctx context.Context, thread store.Thread) string {
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil || task.Status == thread.ReportedStatus || task.Title == UntitledTask {
		return ""
	}
	if service.options.Store.MarkThreadReported(ctx, thread.ID, task.Status) != nil {
		return ""
	}
	return updateLine(task)
}

func (service *Service) MarkReported(ctx context.Context, taskID string) {
	thread, err := service.options.Store.ThreadOfTask(ctx, taskID)
	if err != nil {
		return
	}
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return
	}
	service.options.Store.MarkThreadReported(ctx, thread.ID, task.Status)
}

func updateLine(task store.BotTask) string {
	switch task.Status {
	case store.TaskWorking:
		return fmt.Sprintf("- %s (task %s) is working: the user started or reopened its thread\n", task.Title, task.ID)
	case store.TaskDone, store.TaskDropped:
		return fmt.Sprintf("- %s (task %s) is %s; clean up its thread with clean_up_thread when its folder is no longer needed\n", task.Title, task.ID, task.Status)
	}
	return ""
}

func (service *Service) leftoverFolders(ctx context.Context, threads []store.Thread) string {
	var builder strings.Builder
	now := service.options.Now()
	for _, thread := range threads {
		if thread.Cleaned() || !thread.NudgedAt.IsZero() {
			continue
		}
		task, err := service.options.Store.BotTask(ctx, thread.TaskID)
		if err != nil || !task.Status.Closed() || now.Sub(task.UpdatedAt) < nudgeAfter {
			continue
		}
		thread.NudgedAt = now
		if service.options.Store.UpdateThread(ctx, thread) == nil {
			fmt.Fprintf(&builder, leftoverFolderLine, task.Title, task.ID)
		}
	}
	return builder.String()
}

func shorten(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}
