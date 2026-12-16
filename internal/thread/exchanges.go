package thread

import (
	"context"
	"errors"
)

const maxExchangesWithoutUser = 10

var errTooManyExchanges = errors.New("you and the thread went back and forth 10 times without the user; ask the user before going on")

func (service *Service) countExchange(threadID string) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.exchanges[threadID] >= maxExchangesWithoutUser {
		return errTooManyExchanges
	}
	service.exchanges[threadID]++
	return nil
}

func (service *Service) UserSpoke(ctx context.Context, sessionID string) {
	if thread, found := service.OfSession(ctx, sessionID); found {
		service.resetExchanges(thread.ID)
		return
	}
	session, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || session.BotID == "" {
		return
	}
	bot, err := service.options.Store.Bot(ctx, session.BotID)
	if err != nil || bot.SessionID != sessionID {
		return
	}
	threads, err := service.options.Store.ThreadsOfBot(ctx, bot.ID)
	if err != nil {
		return
	}
	for _, thread := range threads {
		service.resetExchanges(thread.ID)
	}
}

func (service *Service) resetExchanges(threadID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.exchanges, threadID)
}
