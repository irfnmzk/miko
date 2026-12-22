package push

import (
	"context"
	"strings"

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
	if event.Type != api.EventItemAdded || event.Item == nil || len(memberIDs) == 0 {
		return
	}
	go service.noticeItem(event.SessionID, *event.Item, memberIDs)
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	if !worthTelling(finished) {
		return
	}
	botID := finished.Session.BotID
	message := notice{content: api.PushNotice{
		Title: service.botName(ctx, botID),
		Body:  summary(finished.LastReply.Text),
		URL:   "/bots/" + botID,
		Tag:   finished.Session.ID,
	}}
	service.notify([]string{finished.StartedBy}, message)
}

func worthTelling(finished session.FinishedTurn) bool {
	if finished.Trigger != session.TriggerUser || finished.StartedBy == "" || finished.Stopped {
		return false
	}
	if finished.Session.BotID == "" {
		return false
	}
	return finished.LastReply != nil && strings.TrimSpace(finished.LastReply.Text) != ""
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
	return place{sessionID: sessionID, botID: record.BotID, url: "/bots/" + record.BotID}, nil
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
	if err != nil || bot.Name == "" {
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
