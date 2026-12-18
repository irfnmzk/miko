package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) CanSteer(record store.Session) bool {
	agent := service.sessionHarness(record)
	return agent != nil && agent.CanSteer()
}

func (service *Service) steer(ctx context.Context, record store.Session, text string) (api.Item, error) {
	current := service.runningTurn(record.ID)
	if current == nil || !service.CanSteer(record) {
		return api.Item{}, ErrTurnRunning
	}
	harnessSessionID := current.harnessID()
	if harnessSessionID == "" {
		return api.Item{}, ErrTurnRunning
	}
	if err := service.sessionHarness(record).Steer(ctx, harnessSessionID, withSkippedCards(text, service.pendingCardTexts(ctx, record.ID))); err != nil {
		return api.Item{}, err
	}
	current.mutex.Lock()
	service.closeStreaming(ctx, current)
	current.mutex.Unlock()
	steered := service.newItem(record.ID, store.ItemMessage)
	steered.Role = store.RoleUser
	steered.Text = text
	steered.Payload = encode(messagePayload{MemberID: member.CurrentID(ctx), Steered: true})
	if err := service.addItem(ctx, steered); err != nil {
		return api.Item{}, err
	}
	service.skipCardsAnsweredByWriting(ctx, record.ID)
	service.publishSession(ctx, record.ID)
	return toAPIItem(steered), nil
}

func (service *Service) runningTurn(sessionID string) *turn {
	service.turns.Lock()
	defer service.turns.Unlock()
	return service.running[sessionID]
}

func (current *turn) harnessID() string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.harnessSessionID
}

func (service *Service) answerUntakenSteers(ctx context.Context, record store.Session, current *turn, stopped bool) {
	harnessSessionID := current.harnessID()
	agent := service.sessionHarness(record)
	if harnessSessionID == "" || agent == nil || !agent.CanSteer() {
		return
	}
	untaken := agent.TakeBackSteers(ctx, harnessSessionID)
	if stopped || len(untaken) == 0 {
		return
	}
	service.putBackContinuation(record.ID, continuation{trigger: TriggerUser, text: strings.Join(untaken, "\n\n")})
}
