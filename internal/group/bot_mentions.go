package group

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

const maxBotWakes = 15

type wakeResult struct {
	woken   []string
	limited bool
}

func (service *Service) wakeMentioned(ctx context.Context, record store.Group, botID string, message store.Item, startedBy string) wakeResult {
	targets := mentionedOthers(message.Text, service.liveMembers(ctx, record), botID)
	if len(targets) == 0 {
		return wakeResult{}
	}
	used := service.botWakesBefore(ctx, record, message.ID)
	result := wakeResult{}
	attachments := decodeMessage(message).Attachments
	for _, target := range targets {
		if used >= maxBotWakes {
			result.limited = true
			break
		}
		used++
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

func (service *Service) botWakesBefore(ctx context.Context, record store.Group, messageID string) int {
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return 0
	}
	members := service.liveMembers(ctx, record)
	count := 0
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		if item.Kind == store.ItemMessage && item.Role == store.RoleUser {
			break
		}
		if item.ID == messageID {
			continue
		}
		count += wakesOf(item, members)
	}
	return count
}

func wakesOf(item store.Item, members []store.Bot) int {
	if item.Kind == store.ItemHandoff {
		return 1
	}
	if item.Kind != store.ItemMessage || item.Role != store.RoleAssistant {
		return 0
	}
	return len(mentionedOthers(item.Text, members, decodeMessage(item).BotID))
}

func (result wakeResult) summary() string {
	parts := []string{}
	if len(result.woken) > 0 {
		parts = append(parts, "Woke "+strings.Join(result.woken, ", ")+"; they answer in the group when free.")
	}
	if result.limited {
		parts = append(parts, "The bot-to-bot limit for this request is reached, so no more bots were woken. Finish here and report to the user in the group.")
	}
	return strings.Join(parts, " ")
}
