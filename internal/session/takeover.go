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

type takeoverPayload struct {
	State api.TakeoverState `json:"state"`
}

func (service *Service) RequestTakeover(ctx context.Context, sessionID string, reason string) error {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return err
	}
	if _, err := service.settleOpenTakeovers(ctx, sessionID, api.TakeoverReplaced); err != nil {
		return err
	}
	request := service.newItem(sessionID, store.ItemTakeover)
	request.Role = store.RoleAssistant
	request.Text = reason
	request.Payload = encode(takeoverPayload{State: api.TakeoverPending})
	return service.addItem(ctx, request)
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
	if decodeTakeover(request.Payload).State != api.TakeoverPending {
		return ErrTakeoverAnswered
	}
	request.Payload = encode(takeoverPayload{State: answer})
	request.UpdatedAt = service.options.Now()
	if err := service.updateItem(ctx, request); err != nil {
		return err
	}
	service.continueAfterTakeover(ctx, sessionID, takeoverContinuation(request.Text, answer))
	return nil
}

func (service *Service) CancelTakeovers(ctx context.Context, sessionID string) error {
	settled, err := service.settleOpenTakeovers(ctx, sessionID, api.TakeoverCancelled)
	if err != nil {
		return err
	}
	if len(settled) == 0 {
		return ErrNoOpenTakeover
	}
	return nil
}

func (service *Service) settleOpenTakeovers(ctx context.Context, sessionID string, state api.TakeoverState) ([]store.Item, error) {
	items, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	settled := []store.Item{}
	for _, item := range items {
		if item.Kind != store.ItemTakeover || decodeTakeover(item.Payload).State != api.TakeoverPending {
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
	request.Payload = encode(takeoverPayload{State: state})
	request.UpdatedAt = service.options.Now()
	return service.updateItem(ctx, request)
}

type continuation struct {
	trigger string
	text    string
}

func takeoverContinuation(reason string, answer api.TakeoverState) continuation {
	if answer == api.TakeoverSkipped {
		return continuation{trigger: TriggerTakeoverSkipped, text: formatNote(takeoverSkippedNote, reason)}
	}
	return continuation{trigger: TriggerTakeoverDone, text: formatNote(takeoverDoneNote, reason)}
}

func (service *Service) continueAfterTakeover(ctx context.Context, sessionID string, next continuation) {
	service.queueContinuation(sessionID, next)
	if !service.isRunning(sessionID) {
		service.startQueuedContinuation(ctx, sessionID)
	}
}

func (service *Service) queueContinuation(sessionID string, next continuation) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.queued[sessionID] = next
}

func (service *Service) takeQueuedContinuation(sessionID string) (continuation, bool) {
	service.turns.Lock()
	defer service.turns.Unlock()
	next, found := service.queued[sessionID]
	delete(service.queued, sessionID)
	return next, found
}

func (service *Service) startQueuedContinuation(ctx context.Context, sessionID string) {
	next, found := service.takeQueuedContinuation(sessionID)
	if !found {
		return
	}
	if err := service.StartHiddenTurn(ctx, sessionID, next.trigger, next.text); errors.Is(err, ErrTurnRunning) {
		service.queueContinuation(sessionID, next)
	}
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
	return &api.Takeover{State: decodeTakeover(payload).State}
}
