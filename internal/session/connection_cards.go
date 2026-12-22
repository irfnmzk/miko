package session

import (
	"context"
	"encoding/json"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type ConnectionCardRequest struct {
	ChatSessionID string
	BotSessionID  string
	Text          string
	Card          api.ConnectionCard
}

type connectionCardPayload struct {
	api.ConnectionCard
	BotSessionID string `json:"botSessionId"`
	InitiatorID  string `json:"initiatorId,omitempty"`
}

func (service *Service) AddConnectionCard(ctx context.Context, request ConnectionCardRequest) (store.Item, error) {
	if _, err := service.options.Store.Session(ctx, request.ChatSessionID); err != nil {
		return store.Item{}, err
	}
	card := service.newItem(request.ChatSessionID, store.ItemConnection)
	card.Role = store.RoleAssistant
	card.Text = request.Text
	request.Card.State = api.ConnectionCardPending
	card.Payload = encode(connectionCardPayload{ConnectionCard: request.Card, BotSessionID: request.BotSessionID, InitiatorID: service.StartedBy(request.BotSessionID)})
	if err := service.addItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, request.ChatSessionID)
	return card, nil
}

func (service *Service) SettleConnectionCard(ctx context.Context, itemID string, state api.ConnectionCardState, connectionID string, note string) (store.Item, error) {
	card, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, err
	}
	if card.Kind != store.ItemConnection {
		return store.Item{}, store.ErrNotFound
	}
	payload := decodeConnectionCard(card.Payload)
	if payload.State != api.ConnectionCardPending {
		return store.Item{}, ErrCardAnswered
	}
	payload.State = state
	if connectionID != "" {
		payload.ConnectionID = connectionID
	}
	card.Payload = encode(payload)
	card.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, card.SessionID)
	service.continueWith(ctx, payload.BotSessionID, service.continuationWithNote(payload.InitiatorID, note))
	return card, nil
}

func decodeConnectionCard(payload string) connectionCardPayload {
	decoded := connectionCardPayload{ConnectionCard: api.ConnectionCard{State: api.ConnectionCardPending}}
	json.Unmarshal([]byte(payload), &decoded)
	return decoded
}
