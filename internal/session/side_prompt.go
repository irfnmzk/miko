package session

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type sideReply struct {
	record store.Session
	mutex  sync.Mutex
	text   strings.Builder
}

func (service *Service) askHarness(ctx context.Context, record store.Session, text string) (string, error) {
	agent := service.sessionHarness(record)
	harnessSessionID, err := agent.NewSession(ctx, harness.Setup{Cwd: record.Cwd, Owner: ownerOf(record)})
	if err != nil {
		return "", fmt.Errorf("open a side session: %w", err)
	}
	reply := &sideReply{record: record}
	service.turns.Lock()
	service.sideReplies[harnessSessionID] = reply
	service.turns.Unlock()
	defer func() {
		service.turns.Lock()
		delete(service.sideReplies, harnessSessionID)
		service.turns.Unlock()
	}()
	selection := harness.Selection{Model: record.Model, Options: decodeOptions(record.ModelOptions)}
	if err := agent.Configure(ctx, harnessSessionID, selection); err != nil {
		return "", err
	}
	if _, err := agent.Prompt(ctx, harnessSessionID, harness.Prompt{Text: text}); err != nil {
		return "", err
	}
	return strings.TrimSpace(reply.collected()), nil
}

func (service *Service) handleSideEvent(event harness.Event) bool {
	service.turns.Lock()
	reply, found := service.sideReplies[event.HarnessSessionID]
	service.turns.Unlock()
	if !found {
		return false
	}
	switch event.Kind {
	case harness.EventTextDelta:
		reply.add(event.Text)
	case harness.EventTurnCost:
		service.saveSideCost(reply.record, event.Cost)
	}
	return true
}

func (reply *sideReply) add(text string) {
	reply.mutex.Lock()
	defer reply.mutex.Unlock()
	reply.text.WriteString(text)
}

func (reply *sideReply) collected() string {
	reply.mutex.Lock()
	defer reply.mutex.Unlock()
	return reply.text.String()
}

func (service *Service) saveSideCost(record store.Session, amount float64) {
	ctx := context.Background()
	agent := service.sessionHarness(record)
	cost := store.TurnCost{
		SessionID: record.ID,
		BotID:     record.BotID,
		MemberID:  service.botOwner(ctx, record.BotID),
		HarnessID: agent.ID(),
		Unit:      agent.CostUnit(),
		Amount:    amount,
		CreatedAt: service.options.Now(),
	}
	service.saveCost(ctx, cost)
}
