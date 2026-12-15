package group

import (
	"context"
	"slices"

	"github.com/irfnmzk/miko/internal/session"
)

func (service *Service) dropAnswered(ctx context.Context, botID string, finished session.FinishedTurn) {
	if finished.Stopped || finished.Failed {
		return
	}
	current, found := service.activeOf(botID)
	if !found {
		return
	}
	if service.dropShownDeliveries(botID, current.groupID, current.shown) > 0 {
		service.publish(ctx, current.groupID)
	}
}

func (service *Service) dropShownDeliveries(botID string, groupID string, shown []string) int {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	kept := []delivery{}
	for _, queued := range service.queues[botID] {
		if !wasAnswered(queued, groupID, shown) {
			kept = append(kept, queued)
		}
	}
	dropped := len(service.queues[botID]) - len(kept)
	service.queues[botID] = kept
	return dropped
}

func wasAnswered(queued delivery, groupID string, shown []string) bool {
	if queued.groupID != groupID || len(queued.attachments) > 0 {
		return false
	}
	return slices.Contains(shown, queued.triggerItemID)
}
