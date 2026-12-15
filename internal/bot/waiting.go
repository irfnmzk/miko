package bot

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) waitingFor(ctx context.Context, record store.Bot) []api.WaitingItem {
	waiting := service.options.Sessions.WaitingItems(ctx, record.SessionID, "")
	groups, err := service.options.Store.GroupsOfBot(ctx, record.ID)
	if err != nil {
		return waiting
	}
	for _, group := range groups {
		for _, item := range service.options.Sessions.WaitingItems(ctx, group.SessionID, record.ID) {
			item.GroupID = group.ID
			item.GroupName = group.Name
			waiting = append(waiting, item)
		}
	}
	return waiting
}
