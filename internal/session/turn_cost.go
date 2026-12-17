package session

import (
	"context"
	"log"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) recordTurnCost(event harness.Event) {
	ctx := context.Background()
	record, err := service.options.Store.SessionByHarnessSessionID(ctx, event.HarnessSessionID)
	if err != nil {
		log.Printf("record turn cost: %v", err)
		return
	}
	cost := store.TurnCost{
		SessionID: record.ID,
		BotID:     record.BotID,
		GroupID:   service.groupOfTurn(event.HarnessSessionID),
		MemberID:  service.payerOfTurn(ctx, record, event.HarnessSessionID),
		HarnessID: service.sessionHarness(record).ID(),
		Unit:      service.sessionHarness(record).CostUnit(),
		Amount:    event.Cost,
		CreatedAt: service.options.Now(),
	}
	service.saveCost(ctx, cost)
}

func (service *Service) saveCost(ctx context.Context, cost store.TurnCost) {
	if err := service.options.Store.AddTurnCost(ctx, cost); err != nil {
		log.Print(err)
		return
	}
	if service.options.Charged != nil && cost.MemberID != "" {
		service.options.Charged(cost.MemberID)
	}
}

func (service *Service) groupOfTurn(harnessSessionID string) string {
	current := service.turnFor(harnessSessionID)
	if current == nil {
		return ""
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.origin.GroupID
}
