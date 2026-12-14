package group

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxHandoffChain    = 5
	maxPostCharacters  = 8000
	maxFiles           = 10
	readAroundMessages = 10
	readBytes          = 12 << 10
	searchResults      = 10
)

func decodeHandoff(item store.Item) api.Handoff {
	var handoff api.Handoff
	json.Unmarshal([]byte(item.Payload), &handoff)
	return handoff
}

func decodeFiles(item store.Item) []string {
	var fields struct {
		Files []string `json:"files"`
	}
	json.Unmarshal([]byte(item.Payload), &fields)
	return fields.Files
}

func (service *Service) GroupsOf(ctx context.Context, botID string) []store.Group {
	groups, err := service.options.Store.GroupsOfBot(ctx, botID)
	if err != nil {
		return nil
	}
	return groups
}

func (service *Service) GroupsLine(ctx context.Context, botID string) string {
	groups := service.GroupsOf(ctx, botID)
	if len(groups) == 0 {
		return ""
	}
	names := []string{}
	for _, group := range groups {
		names = append(names, fmt.Sprintf("%s (id %s)", group.Name, group.ID))
	}
	return "Your group chats: " + strings.Join(names, ", ") + ". Post in one with send_to_chat and read it with read_chat.\n"
}

func (service *Service) findGroup(ctx context.Context, botID string, chat string) (store.Group, error) {
	wanted := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(chat), "#"))
	for _, group := range service.GroupsOf(ctx, botID) {
		if group.ID == wanted || strings.ToLower(group.Name) == wanted {
			return group, nil
		}
	}
	return store.Group{}, problem.New("You are not in a group chat called " + chat + ".")
}

func (service *Service) SendToChat(ctx context.Context, botID string, chat string, text string, files []string) (string, error) {
	record, err := service.findGroup(ctx, botID, chat)
	if err != nil {
		return "", err
	}
	text = strings.TrimSpace(text)
	if text == "" && len(files) == 0 {
		return "", problem.New("Write the message to post.")
	}
	if len([]rune(text)) > maxPostCharacters {
		return "", problem.New("The message is too long. Put long content in a file and post the path.")
	}
	if len(files) > maxFiles {
		return "", problem.New("Attach at most 10 files.")
	}
	if _, err := service.options.Sessions.PostBotMessage(ctx, record.SessionID, botID, text, files); err != nil {
		return "", err
	}
	service.markActive(botID, record.ID, func(current *activeDelivery) { current.posted = true })
	service.publish(ctx, record.ID)
	return "Posted in " + record.Name + ".", nil
}

func (service *Service) Handoff(ctx context.Context, botID string, target string, message string, files []string) (string, error) {
	current, found := service.activeOf(botID)
	if !found {
		return "", problem.New("You can hand off only while working on a message from a group chat.")
	}
	record, err := service.options.Store.Group(ctx, current.groupID)
	if err != nil {
		return "", err
	}
	member, err := service.findMember(ctx, record, target)
	if err != nil {
		return "", err
	}
	if member.ID == botID {
		return "", problem.New("You cannot hand off to yourself.")
	}
	message = strings.TrimSpace(message)
	if message == "" {
		return "", problem.New("Say what " + member.Name + " should do.")
	}
	if service.handoffsSinceUser(ctx, record) >= maxHandoffChain {
		return "", problem.New("The hand-off limit for this request is reached. Finish here and report to the user in the group instead.")
	}
	if len(files) > 0 {
		message += "\nFiles: " + strings.Join(files, ", ")
	}
	handoff, err := service.options.Sessions.AddHandoff(ctx, record.SessionID, api.Handoff{FromBotID: botID, ToBotID: member.ID}, message)
	if err != nil {
		return "", err
	}
	service.markActive(botID, record.ID, func(current *activeDelivery) { current.handedOff = true })
	service.enqueue(member.ID, delivery{groupID: record.ID, reason: reasonHandoff, triggerItemID: handoff.ID, fromBotID: botID, request: message})
	service.pump(ctx, member.ID)
	service.publish(ctx, record.ID)
	return "Handed off to " + member.Name + ". They start when free; you need not reply in the group.", nil
}

func (service *Service) findMember(ctx context.Context, record store.Group, target string) (store.Bot, error) {
	wanted := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(target), "@"))
	for _, member := range service.liveMembers(ctx, record) {
		if member.ID == wanted || strings.ToLower(member.Name) == wanted {
			return member, nil
		}
	}
	return store.Bot{}, problem.New(target + " is not a member of this group.")
}

func (service *Service) handoffsSinceUser(ctx context.Context, record store.Group) int {
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return 0
	}
	count := 0
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		if item.Kind == store.ItemMessage && item.Role == store.RoleUser {
			break
		}
		if item.Kind == store.ItemHandoff {
			count++
		}
	}
	return count
}

func (service *Service) ReadChat(ctx context.Context, botID string, chat string, around string, query string) (string, error) {
	record, err := service.findGroup(ctx, botID, chat)
	if err != nil {
		return "", err
	}
	items, err := service.options.Store.Items(ctx, record.SessionID)
	if err != nil {
		return "", err
	}
	messages := conversation(items)
	if strings.TrimSpace(query) != "" {
		return service.searchLines(ctx, messages, query), nil
	}
	return service.aroundLines(ctx, messages, around), nil
}

func (service *Service) searchLines(ctx context.Context, messages []store.Item, query string) string {
	words := strings.Fields(strings.ToLower(query))
	var builder strings.Builder
	found := 0
	for index := len(messages) - 1; index >= 0 && found < searchResults; index-- {
		if !containsAll(strings.ToLower(messages[index].Text), words) {
			continue
		}
		found++
		builder.WriteString(shorten(service.chatLine(ctx, messages[index]), 400))
	}
	if found == 0 {
		return "No messages match."
	}
	return builder.String()
}

func containsAll(text string, words []string) bool {
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

func (service *Service) aroundLines(ctx context.Context, messages []store.Item, around string) string {
	center := len(messages) - 1
	for index, message := range messages {
		if message.ID == around {
			center = index
		}
	}
	start := max(0, center-readAroundMessages)
	end := min(len(messages), center+readAroundMessages+1)
	var builder strings.Builder
	for _, message := range messages[start:end] {
		line := service.chatLine(ctx, message)
		if builder.Len()+len(line) > readBytes {
			break
		}
		builder.WriteString(line)
	}
	if builder.Len() == 0 {
		return "The chat is empty."
	}
	return builder.String()
}
