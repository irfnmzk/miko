package session

import (
	"context"
	"encoding/json"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type ComputerCardRequest struct {
	ChatSessionID string
	BotSessionID  string
	Text          string
	Card          api.ComputerCard
}

type computerCardPayload struct {
	api.ComputerCard
	BotSessionID string `json:"botSessionId"`
	InitiatorID  string `json:"initiatorId,omitempty"`
}

func (service *Service) AddComputerCard(ctx context.Context, request ComputerCardRequest) (store.Item, error) {
	if _, err := service.options.Store.Session(ctx, request.ChatSessionID); err != nil {
		return store.Item{}, err
	}
	card := service.newItem(request.ChatSessionID, store.ItemComputer)
	card.Role = store.RoleAssistant
	card.Text = request.Text
	request.Card.State = api.ComputerCardPending
	card.Payload = encode(computerCardPayload{ComputerCard: request.Card, BotSessionID: request.BotSessionID, InitiatorID: service.StartedBy(request.BotSessionID)})
	if err := service.addItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, request.ChatSessionID)
	return card, nil
}

func (service *Service) UpdateComputerCard(ctx context.Context, itemID string, state api.ComputerCardState, progress string, failure string) (store.Item, error) {
	card, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, err
	}
	if card.Kind != store.ItemComputer {
		return store.Item{}, store.ErrNotFound
	}
	payload := decodeComputerCard(card.Payload)
	payload.State = state
	payload.Progress = progress
	payload.Error = failure
	card.Payload = encode(payload)
	card.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, card); err != nil {
		return store.Item{}, err
	}
	service.publishSession(ctx, card.SessionID)
	return card, nil
}

func (service *Service) SettleComputerCard(ctx context.Context, itemID string, state api.ComputerCardState, failure string, note string) (store.Item, error) {
	card, err := service.UpdateComputerCard(ctx, itemID, state, "", failure)
	if err != nil {
		return store.Item{}, err
	}
	if note == "" {
		return card, nil
	}
	payload := decodeComputerCard(card.Payload)
	service.continueWith(ctx, payload.BotSessionID, service.continuationWithNote(payload.InitiatorID, note))
	return card, nil
}

func decodeComputerCard(payload string) computerCardPayload {
	decoded := computerCardPayload{ComputerCard: api.ComputerCard{State: api.ComputerCardPending}}
	json.Unmarshal([]byte(payload), &decoded)
	return decoded
}
