package push

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const bodyLimit = 180

type place struct {
	sessionID string
	botID     string
	url       string
}

func (service *Service) OnPublished(event api.Event, memberIDs []string) {
	if event.Type != api.EventItemAdded || event.Item == nil {
		return
	}
	if _, pending := pendingCardBot(*event.Item); pending {
		service.cards.mark(event.SessionID, service.sender.now())
	}
	if len(memberIDs) == 0 {
		return
	}
	go service.noticeItem(event.SessionID, *event.Item, memberIDs)
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	endedOnCard := service.cards.takeRaisedSince(finished.Session.ID, replyTime(finished))
	if endedOnCard || !hasReply(finished) {
		return
	}
	bot, err := service.store.Bot(ctx, finished.Session.BotID)
	if err != nil || bot.SessionID != finished.Session.ID {
		return
	}
	memberIDs, err := service.store.SessionAudience(ctx, bot.SessionID)
	if err != nil {
		log.Printf("push reply of bot %s: %v", bot.ID, err)
		return
	}
	message := notice{content: api.PushNotice{
		Title: nameOf(bot),
		Body:  summary(finished.LastReply.Text),
		URL:   "/bots/" + bot.ID,
		Tag:   bot.SessionID,
	}}
	service.notify(memberIDs, message)
}

func hasReply(finished session.FinishedTurn) bool {
	if finished.Stopped || finished.LastReply == nil {
		return false
	}
	return strings.TrimSpace(finished.LastReply.Text) != ""
}

func replyTime(finished session.FinishedTurn) time.Time {
	if finished.LastReply == nil {
		return time.Time{}
	}
	return finished.LastReply.CreatedAt
}

func (service *Service) noticeItem(sessionID string, item api.Item, memberIDs []string) {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	where, err := service.placeOf(ctx, sessionID)
	if err != nil {
		return
	}
	message, recipients, found := service.itemNotice(ctx, where, item, memberIDs)
	if found {
		service.notify(recipients, message)
	}
}

func (service *Service) placeOf(ctx context.Context, sessionID string) (place, error) {
	record, err := service.store.Session(ctx, sessionID)
	if err != nil {
		return place{}, err
	}
	where := place{sessionID: sessionID, botID: record.BotID, url: "/bots/" + record.BotID}
	if thread, err := service.store.ThreadOfSession(ctx, sessionID); err == nil {
		where.url += "/threads/" + thread.ID
	}
	return where, nil
}

func (service *Service) itemNotice(ctx context.Context, where place, item api.Item, memberIDs []string) (notice, []string, bool) {
	if botID, pending := pendingCardBot(item); pending {
		return service.cardNotice(ctx, where, item, botID), memberIDs, true
	}
	if isStandingResult(item) {
		return service.standingResultNotice(ctx, where, item), memberIDs, true
	}
	return notice{}, nil, false
}

func (service *Service) cardNotice(ctx context.Context, where place, item api.Item, botID string) notice {
	if botID == "" {
		botID = where.botID
	}
	title := service.botName(ctx, botID) + " needs you"
	return notice{content: api.PushNotice{Title: title, Body: summary(item.Text), URL: where.url, Tag: where.sessionID}, urgent: true}
}

func (service *Service) standingResultNotice(ctx context.Context, where place, item api.Item) notice {
	name := item.Routine
	if name == "" {
		name = item.Watcher
	}
	title := service.botName(ctx, where.botID) + " · " + name
	return notice{content: api.PushNotice{Title: title, Body: summary(item.Text), URL: where.url, Tag: where.sessionID}}
}

func (service *Service) botName(ctx context.Context, botID string) string {
	bot, err := service.store.Bot(ctx, botID)
	if err != nil {
		return nameOf(store.Bot{})
	}
	return nameOf(bot)
}

func nameOf(bot store.Bot) string {
	if bot.Name == "" {
		return "Your bot"
	}
	return bot.Name
}

func isStandingResult(item api.Item) bool {
	return item.Kind == api.ItemMessage && item.Role == string(store.RoleAssistant) && (item.Routine != "" || item.Watcher != "")
}

func pendingCardBot(item api.Item) (string, bool) {
	switch {
	case item.Takeover != nil:
		return item.Takeover.BotID, item.Takeover.State == api.TakeoverPending
	case item.Card != nil:
		return item.Card.BotID, item.Card.State == api.CardPending
	case item.Connection != nil:
		return item.Connection.BotID, item.Connection.State == api.ConnectionCardPending
	case item.Computer != nil:
		return item.Computer.BotID, item.Computer.State == api.ComputerCardPending
	case item.Secret != nil:
		return item.Secret.BotID, item.Secret.State == api.SecretCardPending
	}
	return "", false
}

func summary(text string) string {
	flattened := strings.Join(strings.Fields(text), " ")
	runes := []rune(flattened)
	if len(runes) <= bodyLimit {
		return flattened
	}
	return string(runes[:bodyLimit-1]) + "…"
}
