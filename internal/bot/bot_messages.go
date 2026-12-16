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
	maxBotHops          = 15
	maxBotMessageLength = 8000
	intentRequest       = "request"
	intentUpdate        = "update"
	intentReply         = "reply"
	teammateJobLength   = 100
)

type letter struct {
	fromBotID string
	toBotID   string
	text      string
	intent    string
	reply     bool
	automatic bool
	replied   bool
	hops      int
	startedBy string
}

func (service *Service) SendBotMessage(ctx context.Context, fromBotID string, name string, text string, intent string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("the message is empty")
	}
	if len([]rune(text)) > maxBotMessageLength {
		return "", fmt.Errorf("the message is longer than %d characters; send a shorter one and name files by path", maxBotMessageLength)
	}
	intent, err := checkIntent(intent)
	if err != nil {
		return "", err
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
	if intent == intentReply {
		return service.replyToBot(ctx, sender.SessionID, fromBotID, target, text)
	}
	hops, err := service.nextHop(fromBotID, intent)
	if err != nil {
		return "", err
	}
	row := api.BotMessage{FromBotID: fromBotID, ToBotID: target.ID, Direction: api.BotMessageSent}
	if err := service.options.Sessions.AddBotMessageRow(ctx, sender.SessionID, row, text); err != nil {
		return "", err
	}
	startedBy := service.options.Sessions.StartedBy(sender.SessionID)
	service.post(letter{fromBotID: fromBotID, toBotID: target.ID, text: text, intent: intent, hops: hops, startedBy: startedBy})
	service.deliverLetters(ctx, target.ID)
	if intent == intentUpdate {
		return "Sent to " + target.Name + ". No answer comes back.", nil
	}
	return "Sent to " + target.Name + ". Their answer comes back to you as a new message when they reply; carry on or end your turn.", nil
}

func checkIntent(intent string) (string, error) {
	switch strings.TrimSpace(intent) {
	case "", intentRequest:
		return intentRequest, nil
	case intentUpdate:
		return intentUpdate, nil
	case intentReply:
		return intentReply, nil
	}
	return "", errors.New(`intent must be "request", "update" or "reply"`)
}

func (service *Service) replyToBot(ctx context.Context, senderSessionID string, fromBotID string, target store.Bot, text string) (string, error) {
	hops, err := service.claimReply(fromBotID, target.ID)
	if err != nil {
		return "", err
	}
	row := api.BotMessage{FromBotID: fromBotID, ToBotID: target.ID, Direction: api.BotMessageAnswered}
	if err := service.options.Sessions.AddBotMessageRow(ctx, senderSessionID, row, text); err != nil {
		return "", err
	}
	startedBy := service.options.Sessions.StartedBy(senderSessionID)
	service.post(letter{fromBotID: fromBotID, toBotID: target.ID, text: text, reply: true, hops: hops, startedBy: startedBy})
	service.deliverLetters(ctx, target.ID)
	return "Replied to " + target.Name + ". End your turn now; nothing else you write here is shown to the user.", nil
}

func (service *Service) claimReply(fromBotID string, targetID string) (int, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	current := service.answering[fromBotID]
	if current == nil || current.reply || current.intent != intentRequest || current.fromBotID != targetID {
		return 0, errors.New("you can only reply to a bot whose request you are answering right now; use intent request or update to start a new message")
	}
	if current.replied {
		return 0, errors.New("you already replied to this request; end your turn")
	}
	current.replied = true
	return current.hops, nil
}

func (service *Service) nextHop(fromBotID string, intent string) (int, error) {
	service.mutex.Lock()
	current := service.answering[fromBotID]
	service.mutex.Unlock()
	if current == nil {
		return 1, nil
	}
	if !current.reply && current.intent == intentUpdate && intent == intentUpdate {
		return 0, errors.New("do not answer an update with an update; nothing needs to go back")
	}
	if current.hops >= maxBotHops {
		return 0, errors.New("the bot-to-bot limit for this request is reached; finish here and tell the user what you have")
	}
	return current.hops + 1, nil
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
