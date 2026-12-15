package session

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	freshStartAfterIdle   = 6 * time.Hour
	freshStartFullPercent = 40
)

func (service *Service) handleContextEvent(event harness.Event) bool {
	switch event.Kind {
	case harness.EventCompacted:
		service.markCompacted(event.HarnessSessionID)
		return true
	case harness.EventContextUsage:
		service.options.Store.SetContextPercent(context.Background(), event.HarnessSessionID, event.ContextPercent)
		return true
	case harness.EventTurnCost:
		service.recordTurnCost(event)
		return true
	}
	return false
}

func (service *Service) markCompacted(harnessSessionID string) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.compacted[harnessSessionID] = true
}

func (service *Service) takeCompacted(harnessSessionID string) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	compacted := service.compacted[harnessSessionID]
	delete(service.compacted, harnessSessionID)
	return compacted
}

func (service *Service) startsFreshAfterIdle(record store.Session) bool {
	if record.Location != LocationBot || record.HarnessSessionID == "" {
		return false
	}
	idle := service.options.Now().Sub(record.UpdatedAt)
	return idle >= freshStartAfterIdle && record.ContextPercent >= freshStartFullPercent
}
