package session

import (
	"context"
	"errors"
)

type continuation struct {
	trigger   string
	text      string
	startedBy string
}

func (service *Service) ContinueLater(ctx context.Context, sessionID string, trigger string, text string) {
	service.continueWith(ctx, sessionID, continuation{trigger: trigger, text: text})
}

func (service *Service) continueWith(ctx context.Context, sessionID string, next continuation) {
	service.queueContinuation(sessionID, next)
	if !service.isRunning(sessionID) {
		service.startQueuedContinuation(ctx, sessionID)
	}
}

func (service *Service) queueContinuation(sessionID string, next continuation) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.queued[sessionID] = append(service.queued[sessionID], next)
}

func (service *Service) putBackContinuation(sessionID string, next continuation) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.queued[sessionID] = append([]continuation{next}, service.queued[sessionID]...)
}

func (service *Service) takeQueuedContinuation(sessionID string) (continuation, bool) {
	service.turns.Lock()
	defer service.turns.Unlock()
	queue := service.queued[sessionID]
	if len(queue) == 0 {
		return continuation{}, false
	}
	service.queued[sessionID] = queue[1:]
	if len(queue) == 1 {
		delete(service.queued, sessionID)
	}
	return queue[0], true
}

func (service *Service) startQueuedContinuation(ctx context.Context, sessionID string) {
	next, found := service.takeQueuedContinuation(sessionID)
	if !found {
		return
	}
	if err := service.startHiddenTurn(ctx, sessionID, next.trigger, next.text, next.startedBy); errors.Is(err, ErrTurnRunning) {
		service.putBackContinuation(sessionID, next)
	}
}
