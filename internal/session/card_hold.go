package session

import (
	"context"
	"sync"

	"github.com/irfnmzk/miko/internal/store"
)

type CardHold struct {
	mutex        sync.Mutex
	cardID       string
	botSessionID string
}

type CardAnswer struct {
	Note    string
	Allowed bool
}

type cardWaiter struct {
	botSessionID string
	answers      chan heldAnswer
	runsCall     bool
}

type heldAnswer struct {
	answer   CardAnswer
	fallback func()
}

type cardHoldKey struct{}

func WithCardHold(ctx context.Context) (context.Context, *CardHold) {
	hold := &CardHold{}
	return context.WithValue(ctx, cardHoldKey{}, hold), hold
}

func (hold *CardHold) take(cardID string, botSessionID string) bool {
	hold.mutex.Lock()
	defer hold.mutex.Unlock()
	if hold.cardID != "" {
		return false
	}
	hold.cardID = cardID
	hold.botSessionID = botSessionID
	return true
}

func (hold *CardHold) card() (string, string) {
	hold.mutex.Lock()
	defer hold.mutex.Unlock()
	return hold.cardID, hold.botSessionID
}

func (service *Service) holdPostedCard(ctx context.Context, item store.Item) {
	hold, found := ctx.Value(cardHoldKey{}).(*CardHold)
	if !found || !isPendingCard(item) {
		return
	}
	botSessionID := cardBotSession(item)
	if service.runningTurn(botSessionID) == nil {
		return
	}
	hold.take(item.ID, botSessionID)
}

func (service *Service) AwaitCard(ctx context.Context, hold *CardHold, runsCall bool) (CardAnswer, bool) {
	cardID, botSessionID := hold.card()
	if cardID == "" {
		return CardAnswer{}, false
	}
	current := service.runningTurn(botSessionID)
	if current == nil {
		return CardAnswer{}, false
	}
	defer service.stopWaiting(context.WithoutCancel(ctx), current, botSessionID)
	waiter := &cardWaiter{botSessionID: botSessionID, answers: make(chan heldAnswer, 1), runsCall: runsCall}
	service.addWaiter(cardID, waiter)
	current.setWaitingOnCard(true)
	service.publishSession(ctx, botSessionID)
	if !service.stillAwaitable(ctx, cardID) {
		service.giveUpWaiting(cardID, waiter)
		return CardAnswer{}, false
	}
	select {
	case held := <-waiter.answers:
		current.releaseApproval()
		return held.answer, true
	case <-ctx.Done():
	case <-current.ended:
	}
	service.giveUpWaiting(cardID, waiter)
	return CardAnswer{}, false
}

func (service *Service) stopWaiting(ctx context.Context, current *turn, botSessionID string) {
	current.setWaitingOnCard(false)
	service.publishSession(ctx, botSessionID)
}

func (service *Service) stillAwaitable(ctx context.Context, cardID string) bool {
	card, err := service.options.Store.Item(ctx, cardID)
	return err == nil && isAwaitableCard(card)
}

func (service *Service) addWaiter(cardID string, waiter *cardWaiter) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.waiters[cardID] = waiter
}

func (service *Service) dropWaiter(cardID string, waiter *cardWaiter) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	if service.waiters[cardID] != waiter {
		return false
	}
	delete(service.waiters, cardID)
	return true
}

func (service *Service) giveUpWaiting(cardID string, waiter *cardWaiter) {
	if service.dropWaiter(cardID, waiter) {
		return
	}
	held := <-waiter.answers
	held.fallback()
}

func (service *Service) waiterRunsCall(cardID string) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	waiter, found := service.waiters[cardID]
	return found && waiter.runsCall
}

func (service *Service) wakeForCard(ctx context.Context, cardID string, answer CardAnswer, fallback func()) {
	if service.handToWaiter(cardID, heldAnswer{answer: answer, fallback: fallback}) {
		return
	}
	fallback()
}

func (service *Service) handToWaiter(cardID string, held heldAnswer) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	waiter, found := service.waiters[cardID]
	if !found {
		return false
	}
	delete(service.waiters, cardID)
	waiter.answers <- held
	return true
}

func (service *Service) wakeWithNote(ctx context.Context, card store.Item, botSessionID string, initiatorID string, note string) {
	ctx = context.WithoutCancel(ctx)
	service.wakeForCard(ctx, card.ID, CardAnswer{Note: note}, func() {
		service.continueWith(ctx, botSessionID, service.continuationWithNote(initiatorID, note))
	})
}

func (service *Service) IsWaitingOnCard(sessionID string) bool {
	current := service.runningTurn(sessionID)
	return current != nil && current.isWaitingOnCard()
}

func cardBotSession(item store.Item) string {
	switch item.Kind {
	case store.ItemTakeover:
		return takeoverBotSession(item)
	case store.ItemConnection:
		return decodeConnectionCard(item.Payload).BotSessionID
	case store.ItemComputer:
		return decodeComputerCard(item.Payload).BotSessionID
	case store.ItemSecret:
		return decodeSecretCard(item.Payload).BotSessionID
	default:
		return decodeCard(item.Payload).BotSessionID
	}
}
