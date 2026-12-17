package group

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

type wakeResult struct {
	woken []string
}

func (service *Service) wakeMentioned(ctx context.Context, record store.Group, botID string, message store.Item, startedBy string) wakeResult {
	targets := mentionedOthers(message.Text, service.liveMembers(ctx, record), botID)
	if len(targets) == 0 {
		return wakeResult{}
	}
	result := wakeResult{}
	attachments := decodeMessage(message).Attachments
	for _, target := range targets {
		service.enqueue(target.ID, delivery{
			groupID:       record.ID,
			reason:        reasonBotMention,
			triggerItemID: message.ID,
			fromBotID:     botID,
			request:       message.Text,
			attachments:   attachments,
			startedBy:     startedBy,
		})
		result.woken = append(result.woken, target.Name)
	}
	for _, target := range targets {
		service.pump(ctx, target.ID)
	}
	return result
}

func (service *Service) startedByOf(ctx context.Context, botID string) string {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return ""
	}
	return service.options.Sessions.StartedBy(bot.SessionID)
}

func mentionedOthers(text string, members []store.Bot, botID string) []store.Bot {
	mentioned, _ := mentions(text, members)
	others := []store.Bot{}
	for _, member := range mentioned {
		if member.ID != botID {
			others = append(others, member)
		}
	}
	return others
}

func (result wakeResult) summary() string {
	if len(result.woken) == 0 {
		return ""
	}
	return "Woke " + strings.Join(result.woken, ", ") + "; they answer in the group when free."
}
