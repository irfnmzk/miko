package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxBotMessageLength = 8000
	teammateJobLength   = 100
	maxBotExchange      = 30
)

type letter struct {
	fromBotID   string
	toBotID     string
	text        string
	needsAnswer bool
	startedBy   string
}

type outgoing struct {
	fromBotID   string
	name        string
	text        string
	needsAnswer bool
}

func (service *Service) SendBotMessage(ctx context.Context, message outgoing) (string, error) {
	fromBotID, name, text := message.fromBotID, message.name, message.text
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("the message is empty")
	}
	if len([]rune(text)) > maxBotMessageLength {
		return "", fmt.Errorf("the message is longer than %d characters; send a shorter one and name files by path", maxBotMessageLength)
	}
	sender, err := service.options.Store.Bot(ctx, fromBotID)
	if err != nil {
		return "", err
	}
	if service.options.Sessions.RunningOrigin(sender.SessionID).IsGroup() {
		return "", errors.New("you are answering in a group chat: @mention the bot in your group message instead")
	}
	target, err := service.teammate(ctx, fromBotID, name)
	if err != nil {
		return "", err
	}
	if service.exchangeSinceUser(ctx, sender.SessionID, target.ID) >= maxBotExchange {
		return "", fmt.Errorf("you and %s have sent each other %d messages since the user last wrote here; stop now and tell the user in one short line where things stand", target.Name, maxBotExchange)
	}
	row := api.BotMessage{FromBotID: fromBotID, ToBotID: target.ID, Direction: api.BotMessageSent}
	if err := service.options.Sessions.AddBotMessageRow(ctx, sender.SessionID, row, text); err != nil {
		return "", err
	}
	startedBy := service.options.Sessions.StartedBy(sender.SessionID)
	service.post(letter{fromBotID: fromBotID, toBotID: target.ID, text: text, needsAnswer: message.needsAnswer, startedBy: startedBy})
	service.deliverLetters(ctx, target.ID)
	if !message.needsAnswer {
		return "Sent to " + target.Name + ". It needs no answer, so none comes back.", nil
	}
	return "Sent to " + target.Name + ". Its answer comes to you as a new message.", nil
}

func (service *Service) exchangeSinceUser(ctx context.Context, sessionID string, otherBotID string) int {
	items, err := service.options.Sessions.Items(ctx, sessionID)
	if err != nil {
		return 0
	}
	count := 0
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		if item.Kind == api.ItemMessage && item.Role == "user" {
			break
		}
		if item.Kind == api.ItemBotMessage && item.BotMessage != nil && (item.BotMessage.FromBotID == otherBotID || item.BotMessage.ToBotID == otherBotID) {
			count++
		}
	}
	return count
}

func (service *Service) teammate(ctx context.Context, fromBotID string, name string) (store.Bot, error) {
	name = strings.TrimPrefix(strings.TrimSpace(name), "@")
	teammates, err := service.teammates(ctx, fromBotID)
	if err != nil {
		return store.Bot{}, err
	}
	matches := []store.Bot{}
	for _, candidate := range teammates {
		if candidate.ID == name || strings.EqualFold(candidate.Name, name) {
			matches = append(matches, candidate)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if self, err := service.options.Store.Bot(ctx, fromBotID); err == nil && strings.EqualFold(self.Name, name) {
		return store.Bot{}, errors.New("that is you; message another bot")
	}
	if len(matches) > 1 {
		return store.Bot{}, fmt.Errorf("several bots are named %s; use one of these ids: %s", name, botIDs(matches))
	}
	return store.Bot{}, fmt.Errorf("no bot named %s; your teammates are: %s", name, botNames(teammates))
}

func (service *Service) teammates(ctx context.Context, botID string) ([]store.Bot, error) {
	self, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return nil, err
	}
	records, err := service.options.Store.BotsOf(ctx, self.OwnerID)
	if err != nil {
		return nil, err
	}
	teammates := []store.Bot{}
	for _, record := range records {
		if record.ID != botID && record.ArchivedAt.IsZero() {
			teammates = append(teammates, record)
		}
	}
	return teammates, nil
}

func botIDs(records []store.Bot) string {
	ids := []string{}
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	return strings.Join(ids, ", ")
}

func botNames(records []store.Bot) string {
	if len(records) == 0 {
		return "none"
	}
	names := []string{}
	for _, record := range records {
		names = append(names, record.Name)
	}
	return strings.Join(names, ", ")
}

func (service *Service) teammatesSection(ctx context.Context, botID string) string {
	teammates, err := service.teammates(ctx, botID)
	if err != nil || len(teammates) == 0 {
		return ""
	}
	var builder strings.Builder
	builder.WriteString("\nYour teammates (other bots working for this user; message one directly with message_bot):\n")
	for _, teammate := range teammates {
		fmt.Fprintf(&builder, "- %s: %s\n", teammate.Name, service.jobSummary(ctx, teammate.ID))
	}
	return builder.String()
}

func (service *Service) jobSummary(ctx context.Context, botID string) string {
	job, err := service.options.Store.CurrentJob(ctx, botID)
	if err != nil || strings.TrimSpace(job.Text) == "" {
		return "no job set yet"
	}
	firstLine, _, _ := strings.Cut(strings.TrimSpace(job.Text), "\n")
	return shorten(firstLine, teammateJobLength)
}
