package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerTakeoverDone    = "the user finished the step on your computer"
	TriggerTakeoverSkipped = "the user skipped the step on your computer"
)

const (
	takeoverDoneNote    = "The user finished this step on your computer: %s\nLook at the screen again (browser snapshot) before acting on it. Do not ask for a takeover again for this same step."
	takeoverSkippedNote = "The user skipped this step on your computer: %s\nContinue without assuming it was done. Look at the screen again before acting on it. Do not ask for a takeover again for this same step unless you still cannot go on."
)

var (
	ErrTakeoverAnswered = problem.New("This request is no longer open.")
	ErrNoOpenTakeover   = errors.New("you have no open takeover request")
)

type TakeoverRequest struct {
	ChatSessionID string
	BotSessionID  string
	BotID         string
	Reason        string
}

type takeoverPayload struct {
	State        api.TakeoverState `json:"state"`
	BotID        string            `json:"botId,omitempty"`
	BotSessionID string            `json:"botSessionId,omitempty"`
	InitiatorID  string            `json:"initiatorId,omitempty"`
}

func takeoverBotSession(item store.Item) string {
	if botSessionID := decodeTakeover(item.Payload).BotSessionID; botSessionID != "" {
		return botSessionID
	}
	return item.SessionID
}

func (service *Service) RequestTakeover(ctx context.Context, request TakeoverRequest) ([]store.Item, error) {
	if _, err := service.options.Store.Session(ctx, request.ChatSessionID); err != nil {
		return nil, err
	}
	replaced, err := service.settleOpenTakeovers(ctx, request.BotSessionID, api.TakeoverReplaced)
	if err != nil {
		return replaced, err
	}
	item := service.newItem(request.ChatSessionID, store.ItemTakeover)
	item.Role = store.RoleAssistant
	item.Text = request.Reason
	item.Payload = encode(takeoverPayload{State: api.TakeoverPending, BotID: request.BotID, BotSessionID: request.BotSessionID, InitiatorID: service.StartedBy(request.BotSessionID)})
	if err := service.addItem(ctx, item); err != nil {
		return replaced, err
	}
	service.publishSession(ctx, request.ChatSessionID)
	return replaced, nil
}

func (service *Service) AnswerTakeover(ctx context.Context, sessionID string, itemID string, answer api.TakeoverState) error {
	if answer != api.TakeoverDone && answer != api.TakeoverSkipped {
		return problem.New("Answer done or skipped.")
	}
	request, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return err
	}
	if request.SessionID != sessionID || request.Kind != store.ItemTakeover {
		return store.ErrNotFound
	}
	if err := service.requireCardOwner(ctx, request); err != nil {
		return err
	}
	if decodeTakeover(request.Payload).State != api.TakeoverPending {
		return ErrTakeoverAnswered
	}
	if err := service.settleTakeover(ctx, request, answer); err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	next := takeoverContinuation(request.Text, answer, decodeTakeover(request.Payload).InitiatorID)
	botSessionID := takeoverBotSession(request)
	service.wakeForCard(ctx, request.ID, CardAnswer{Note: next.text}, func() {
		service.continueWith(context.WithoutCancel(ctx), botSessionID, next)
	})
	return nil
}

func (service *Service) CancelTakeovers(ctx context.Context, botSessionID string) ([]store.Item, error) {
	settled, err := service.settleOpenTakeovers(ctx, botSessionID, api.TakeoverCancelled)
	if err != nil {
		return settled, err
	}
	if len(settled) == 0 {
		return nil, ErrNoOpenTakeover
	}
	return settled, nil
}

func (service *Service) settleOpenTakeovers(ctx context.Context, botSessionID string, state api.TakeoverState) ([]store.Item, error) {
	items, err := service.options.Store.ItemsOfKind(ctx, store.ItemTakeover)
	if err != nil {
		return nil, err
	}
	settled := []store.Item{}
	for _, item := range items {
		if decodeTakeover(item.Payload).State != api.TakeoverPending || takeoverBotSession(item) != botSessionID {
			continue
		}
		if err := service.settleTakeover(ctx, item, state); err != nil {
			return settled, err
		}
		settled = append(settled, item)
	}
	return settled, nil
}

func (service *Service) settleTakeover(ctx context.Context, request store.Item, state api.TakeoverState) error {
	payload := decodeTakeover(request.Payload)
	payload.State = state
	request.Payload = encode(payload)
	request.UpdatedAt = service.options.Now()
	return service.updateItem(ctx, request)
}

func takeoverContinuation(reason string, answer api.TakeoverState, startedBy string) continuation {
	if answer == api.TakeoverSkipped {
		return continuation{trigger: TriggerTakeoverSkipped, text: formatNote(takeoverSkippedNote, reason), startedBy: startedBy}
	}
	return continuation{trigger: TriggerTakeoverDone, text: formatNote(takeoverDoneNote, reason), startedBy: startedBy}
}

func formatNote(note string, reason string) string {
	return fmt.Sprintf(note, reason)
}

func decodeTakeover(payload string) takeoverPayload {
	decoded := takeoverPayload{State: api.TakeoverPending}
	json.Unmarshal([]byte(payload), &decoded)
	return decoded
}

func toAPITakeover(payload string) *api.Takeover {
	decoded := decodeTakeover(payload)
	return &api.Takeover{State: decoded.State, BotID: decoded.BotID}
}
