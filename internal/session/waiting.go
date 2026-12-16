package session

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) WaitingItems(ctx context.Context, sessionID string, botID string) []api.WaitingItem {
	items, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return []api.WaitingItem{}
	}
	waiting := []api.WaitingItem{}
	for _, item := range items {
		if !isPendingCard(item) || (botID != "" && cardBotID(item) != botID) {
			continue
		}
		waiting = append(waiting, api.WaitingItem{ItemID: item.ID, SessionID: sessionID, Kind: api.ItemKind(item.Kind), Text: item.Text})
	}
	return waiting
}

func cardBotID(item store.Item) string {
	if item.Kind == store.ItemTakeover {
		return decodeTakeover(item.Payload).BotID
	}
	if item.Kind == store.ItemConnection {
		return decodeConnectionCard(item.Payload).BotID
	}
	if item.Kind == store.ItemComputer {
		return decodeComputerCard(item.Payload).BotID
	}
	if item.Kind == store.ItemSecret {
		return decodeSecretCard(item.Payload).BotID
	}
	return decodeCard(item.Payload).BotID
}
