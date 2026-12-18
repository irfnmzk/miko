package thread

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const titleFromMessageLength = 60

func (service *Service) nameFromFirstMessage(ctx context.Context, thread *store.Thread) {
	if thread.Title != UntitledTask {
		return
	}
	title := service.firstUserLine(ctx, thread.SessionID)
	if title == "" {
		return
	}
	thread.Title = title
	service.options.Store.SetSessionTitle(ctx, thread.SessionID, title)
	service.save(ctx, *thread)
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil {
		return
	}
	task.Title = title
	task.UpdatedAt = service.options.Now()
	service.options.Store.UpdateBotTask(ctx, task)
}

func (service *Service) Renamed(ctx context.Context, task store.BotTask) {
	thread, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	if err != nil {
		return
	}
	thread.Title = task.Title
	service.options.Store.SetSessionTitle(ctx, thread.SessionID, task.Title)
	service.save(ctx, thread)
}

func (service *Service) firstUserLine(ctx context.Context, sessionID string) string {
	items, err := service.options.Sessions.Items(ctx, sessionID)
	if err != nil {
		return ""
	}
	for _, item := range items {
		if item.Kind != api.ItemMessage || item.Role != "user" {
			continue
		}
		line, _, _ := strings.Cut(strings.TrimSpace(item.Text), "\n")
		return shorten(line, titleFromMessageLength)
	}
	return ""
}
