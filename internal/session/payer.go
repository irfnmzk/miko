package session

import (
	"context"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) payerOf(ctx context.Context, sessionID string, startedBy string) (string, error) {
	payer := startedBy
	if payer == "" {
		payer = service.botOwnerOfSession(ctx, sessionID)
	}
	if payer != "" && service.options.CheckSpend != nil {
		if err := service.options.CheckSpend(ctx, payer, service.costUnitOfSession(ctx, sessionID)); err != nil {
			return "", err
		}
	}
	return payer, nil
}

func (service *Service) costUnitOfSession(ctx context.Context, sessionID string) string {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return harness.UnitCredits
	}
	return service.sessionHarness(record).CostUnit()
}

func (service *Service) botOwnerOfSession(ctx context.Context, sessionID string) string {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || record.BotID == "" {
		return ""
	}
	return service.botOwner(ctx, record.BotID)
}

func (service *Service) botOwner(ctx context.Context, botID string) string {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return ""
	}
	return bot.OwnerID
}

func (service *Service) payerOfTurn(ctx context.Context, record store.Session, harnessSessionID string) string {
	if current := service.turnFor(harnessSessionID); current != nil {
		current.mutex.Lock()
		startedBy := current.startedBy
		current.mutex.Unlock()
		if startedBy != "" {
			return startedBy
		}
	}
	return service.botOwner(ctx, record.BotID)
}

func (service *Service) StartedBy(sessionID string) string {
	service.turns.Lock()
	current := service.running[sessionID]
	service.turns.Unlock()
	if current == nil {
		return ""
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.startedBy
}

func (service *Service) IsGuestTurn(ctx context.Context, sessionID string) bool {
	startedBy := service.StartedBy(sessionID)
	return startedBy != "" && startedBy != service.botOwnerOfSession(ctx, sessionID)
}

func (service *Service) AddNotice(ctx context.Context, sessionID string, text string) {
	service.addNotice(ctx, sessionID, store.ItemNotice, text)
	service.publishSession(ctx, sessionID)
}

var errNotBotOwner = problem.New("Only the bot's owner can answer this.")

func (service *Service) RequireCardActor(ctx context.Context, card store.Item) error {
	return service.requireCardOwner(ctx, card)
}

func (service *Service) requireCardOwner(ctx context.Context, card store.Item) error {
	current, found := member.Current(ctx)
	if !found || current.ID == service.botOwner(ctx, cardBotID(card)) {
		return nil
	}
	if card.Kind == store.ItemQuestion && current.ID == cardInitiator(card) {
		return nil
	}
	return errNotBotOwner
}

func cardInitiator(item store.Item) string {
	switch item.Kind {
	case store.ItemTakeover:
		return decodeTakeover(item.Payload).InitiatorID
	case store.ItemConnection:
		return decodeConnectionCard(item.Payload).InitiatorID
	case store.ItemComputer:
		return decodeComputerCard(item.Payload).InitiatorID
	case store.ItemSecret:
		return decodeSecretCard(item.Payload).InitiatorID
	default:
		return decodeCard(item.Payload).InitiatorID
	}
}
