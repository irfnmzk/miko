package session

import (
	"context"
	"encoding/json"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type SecretCardRequest struct {
	ChatSessionID string
	BotSessionID  string
	Text          string
	Card          api.SecretCard
}

type secretCardPayload struct {
	api.SecretCard
	BotSessionID string `json:"botSessionId"`
	InitiatorID  string `json:"initiatorId,omitempty"`
}

func (service *Service) AddSecretCard(ctx context.Context, request SecretCardRequest) (store.Item, error) {
	if _, err := service.options.Store.Session(ctx, request.ChatSessionID); err != nil {
		return store.Item{}, err
	}
	card := service.newItem(request.ChatSessionID, store.ItemSecret)
	card.Role = store.RoleAssistant
	card.Text = request.Text
	request.Card.State = api.SecretCardPending
	if request.Card.Fields == nil {
		request.Card.Fields = []api.SecretField{}
	}
	card.Payload = encode(secretCardPayload{SecretCard: request.Card, BotSessionID: request.BotSessionID, InitiatorID: service.StartedBy(request.BotSessionID)})
	if err := service.addItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, request.ChatSessionID)
	return card, nil
}

func (service *Service) SecretCard(ctx context.Context, itemID string) (store.Item, api.SecretCard, error) {
	card, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, api.SecretCard{}, err
	}
	if card.Kind != store.ItemSecret {
		return store.Item{}, api.SecretCard{}, store.ErrNotFound
	}
	return card, decodeSecretCard(card.Payload).SecretCard, nil
}

func (service *Service) SettleSecretCard(ctx context.Context, itemID string, state api.SecretCardState, note string) (store.Item, error) {
	card, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, err
	}
	if card.Kind != store.ItemSecret {
		return store.Item{}, store.ErrNotFound
	}
	payload := decodeSecretCard(card.Payload)
	if payload.State != api.SecretCardPending {
		return store.Item{}, ErrCardAnswered
	}
	payload.State = state
	card.Payload = encode(payload)
	card.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, card.SessionID)
	service.continueWith(ctx, payload.BotSessionID, service.continuationWithNote(payload.InitiatorID, note))
	return card, nil
}

func decodeSecretCard(payload string) secretCardPayload {
	decoded := secretCardPayload{SecretCard: api.SecretCard{State: api.SecretCardPending, Fields: []api.SecretField{}}}
	json.Unmarshal([]byte(payload), &decoded)
	return decoded
}
