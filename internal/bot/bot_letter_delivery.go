package bot

import (
	"context"
	"errors"
	"log"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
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
		service.finishAnswering(botID)
	}
}

func (service *Service) takeLetter(botID string) (letter, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	queue := service.letters[botID]
	if service.answering[botID] != nil || len(queue) == 0 {
		return letter{}, false
	}
	next := queue[0]
	service.letters[botID] = queue[1:]
	service.answering[botID] = &next
	return next, true
}

func (service *Service) putLetterBack(next letter) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.answering, next.toBotID)
	service.letters[next.toBotID] = append([]letter{next}, service.letters[next.toBotID]...)
}

func (service *Service) finishAnswering(botID string) *letter {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	current := service.answering[botID]
	delete(service.answering, botID)
	return current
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
	trigger := session.TriggerBotMessage
	if next.reply {
		row.Direction = api.BotMessageReply
		row.Automatic = next.automatic
		trigger = session.TriggerBotReply
	}
	return service.options.Sessions.StartBotMessageTurn(ctx, receiver.SessionID, row, next.text, trigger, letterPrompt(senderName, next), next.startedBy)
}

func (service *Service) botName(ctx context.Context, botID string) string {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "Another bot"
	}
	return record.Name
}

func (service *Service) afterLetterTurn(ctx context.Context, finished session.FinishedTurn) {
	botID := finished.Session.BotID
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil || record.SessionID != finished.Session.ID {
		return
	}
	if finished.Trigger == session.TriggerBotMessage || finished.Trigger == session.TriggerBotReply {
		service.answerBack(ctx, service.finishAnswering(botID), finished)
	}
	service.deliverLetters(ctx, botID)
}

func (service *Service) answerBack(ctx context.Context, answered *letter, finished session.FinishedTurn) {
	if answered == nil || answered.reply || answered.intent != intentRequest {
		return
	}
	if answered.replied {
		service.hideTurnText(ctx, answered.toBotID, finished.Session.ID, finished.Replies)
		return
	}
	service.replyForTheBot(ctx, answered, finished)
}

func (service *Service) replyForTheBot(ctx context.Context, answered *letter, finished session.FinishedTurn) {
	text := answerText(finished)
	if count := len(finished.Replies); count > 0 {
		service.hideTurnText(ctx, answered.toBotID, finished.Session.ID, finished.Replies[:count-1])
		row := api.BotMessage{FromBotID: answered.toBotID, ToBotID: answered.fromBotID, Direction: api.BotMessageAnswered, Automatic: true}
		if err := service.options.Sessions.ShowAsBotMessage(ctx, finished.Replies[count-1], row); err != nil {
			log.Printf("show the answer to bot %s: %v", answered.fromBotID, err)
		}
		service.PublishBot(ctx, answered.toBotID)
	}
	service.post(letter{fromBotID: answered.toBotID, toBotID: answered.fromBotID, text: text, reply: true, automatic: true, hops: answered.hops, startedBy: finished.StartedBy})
	service.deliverLetters(ctx, answered.fromBotID)
}

func (service *Service) hideTurnText(ctx context.Context, botID string, sessionID string, records []store.Item) {
	if len(records) == 0 {
		return
	}
	if err := service.options.Sessions.HideAsActivity(ctx, sessionID, records); err != nil {
		log.Printf("hide a bot's text for bot %s: %v", botID, err)
	}
	service.PublishBot(ctx, botID)
}

func answerText(finished session.FinishedTurn) string {
	switch {
	case finished.Stopped:
		return "(stopped before answering)"
	case finished.Failed:
		return "(could not answer: the turn failed)"
	case finished.LastReply == nil || finished.LastReply.Text == "":
		return "(answered without any text)"
	}
	return finished.LastReply.Text
}
