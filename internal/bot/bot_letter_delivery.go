package bot

import (
	"context"
	"errors"
	"log"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
)

func (service *Service) post(next letter) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.letters[next.toBotID] = append(service.letters[next.toBotID], next)
}

func (service *Service) deliverLetters(ctx context.Context, botID string) {
	for {
		next, found := service.takeLetter(botID)
		if !found {
			return
		}
		err := service.startLetterTurn(ctx, next)
		if errors.Is(err, session.ErrTurnRunning) {
			service.putLetterBack(next)
			return
		}
		if err == nil {
			return
		}
		log.Printf("deliver a message to bot %s: %v", botID, err)
	}
}

func (service *Service) takeLetter(botID string) (letter, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	queue := service.letters[botID]
	if len(queue) == 0 {
		return letter{}, false
	}
	next := queue[0]
	service.letters[botID] = queue[1:]
	return next, true
}

func (service *Service) putLetterBack(next letter) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.letters[next.toBotID] = append([]letter{next}, service.letters[next.toBotID]...)
}

func (service *Service) startLetterTurn(ctx context.Context, next letter) error {
	receiver, err := service.options.Store.Bot(ctx, next.toBotID)
	if err != nil {
		return err
	}
	if !receiver.ArchivedAt.IsZero() {
		return errors.New("the bot is archived")
	}
	senderName := service.botName(ctx, next.fromBotID)
	row := api.BotMessage{FromBotID: next.fromBotID, ToBotID: next.toBotID, Direction: api.BotMessageReceived}
	return service.options.Sessions.StartBotMessageTurn(ctx, receiver.SessionID, row, next.text, session.TriggerBotMessage, letterPrompt(senderName, next.text), next.startedBy)
}

func (service *Service) botName(ctx context.Context, botID string) string {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "Another bot"
	}
	return record.Name
}

func (service *Service) afterLetterTurn(ctx context.Context, finished session.FinishedTurn) {
	record, err := service.options.Store.Bot(ctx, finished.Session.BotID)
	if err != nil || record.SessionID != finished.Session.ID {
		return
	}
	service.deliverLetters(ctx, record.ID)
}
