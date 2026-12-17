package session

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) ThreadTranscript(ctx context.Context, sessionID string) ([]string, error) {
	items, err := service.options.Store.Items(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for _, item := range items {
		if line := threadTranscriptLine(item); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func threadTranscriptLine(item store.Item) string {
	switch item.Kind {
	case store.ItemMessage:
		return threadMessageLine(item)
	case store.ItemToolCall:
		return labeled("Tool", decodeToolCall(item.Payload).Title)
	case store.ItemNotice:
		return strings.TrimSpace(item.Text)
	case store.ItemError:
		return labeled("Error", item.Text)
	case store.ItemApproval, store.ItemQuestion:
		return cardLine(item)
	}
	return ""
}

func threadMessageLine(item store.Item) string {
	text := strings.TrimSpace(strings.TrimSpace(item.Text) + "\n" + attachmentNote(item.Payload))
	if item.Role == store.RoleUser {
		return labeled("User", text)
	}
	if isThreadRequest(item.Payload) {
		return labeled("Request", text)
	}
	return labeled("Thread", text)
}

func isThreadRequest(payload string) bool {
	var decoded messagePayload
	if payload == "" || json.Unmarshal([]byte(payload), &decoded) != nil {
		return false
	}
	return decoded.Thread != nil
}

func cardLine(item store.Item) string {
	card := decodeCard(item.Payload)
	line := labeled("Card", item.Text)
	switch {
	case card.State == api.CardPending:
		return line + " (waiting for the user)"
	case card.Answer != "":
		return line + " (answered: " + card.Answer + ")"
	}
	return line + " (" + string(card.State) + ")"
}

func labeled(label string, text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	return label + ": " + text
}
