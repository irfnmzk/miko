package bot

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) waitingFor(ctx context.Context, record store.Bot) []api.WaitingItem {
	waiting := service.options.Sessions.WaitingItems(ctx, record.SessionID, "")
	waiting = append(waiting, service.waitingInThreads(ctx, record.ID)...)
	return waiting
}

func (service *Service) waitingInThreads(ctx context.Context, botID string) []api.WaitingItem {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return nil
	}
	waiting := []api.WaitingItem{}
	for _, thread := range threads {
		task, err := service.options.Store.BotTask(ctx, thread.TaskID)
		if err != nil || task.Status.Closed() {
			continue
		}
		for _, item := range service.options.Sessions.WaitingItems(ctx, thread.SessionID, "") {
			item.ThreadID = thread.ID
			item.TaskID = task.ID
			item.TaskTitle = task.Title
			waiting = append(waiting, item)
		}
	}
	return waiting
}
