package session

import (
	"encoding/json"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	toolStatusPending   = "pending"
	toolStatusCompleted = "completed"
	toolStatusFailed    = "failed"
)

func newToolCall(id string) api.ToolCall {
	return api.ToolCall{ID: id, Status: toolStatusPending, Diffs: []api.Diff{}, Locations: []string{}}
}

func mergeToolCall(toolCall api.ToolCall, update harness.ToolCall) api.ToolCall {
	toolCall.Title = firstNonEmpty(update.Title, toolCall.Title)
	toolCall.Kind = firstNonEmpty(update.Kind, toolCall.Kind)
	toolCall.Status = firstNonEmpty(update.Status, toolCall.Status)
	toolCall.Input = firstNonEmpty(update.Input, toolCall.Input)
	toolCall.Output = firstNonEmpty(update.Output, toolCall.Output)
	if len(update.Diffs) > 0 {
		toolCall.Diffs = make([]api.Diff, 0, len(update.Diffs))
		for _, diff := range update.Diffs {
			toolCall.Diffs = append(toolCall.Diffs, api.Diff{Path: diff.Path, OldText: diff.OldText, NewText: diff.NewText})
		}
	}
	if len(update.Locations) > 0 {
		toolCall.Locations = update.Locations
	}
	return toolCall
}

func isFinished(status string) bool {
	return status == toolStatusCompleted || status == toolStatusFailed
}

func toAPIPlan(entries []harness.PlanEntry) []api.PlanEntry {
	plan := make([]api.PlanEntry, 0, len(entries))
	for _, entry := range entries {
		plan = append(plan, api.PlanEntry{Content: entry.Content, Status: entry.Status, Priority: entry.Priority})
	}
	return plan
}

func APIItem(record store.Item) api.Item {
	return toAPIItem(record)
}

func toAPIItem(record store.Item) api.Item {
	item := api.Item{
		ID:        record.ID,
		SessionID: record.SessionID,
		Kind:      api.ItemKind(record.Kind),
		Role:      string(record.Role),
		Text:      record.Text,
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt: record.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	switch record.Kind {
	case store.ItemMessage:
		var payload messagePayload
		json.Unmarshal([]byte(record.Payload), &payload)
		item.Attachments = payload.Attachments
		item.Routine = payload.Routine
		item.Watcher = payload.Watcher
		item.Thread = payload.Thread
		item.BotID = payload.BotID
		item.MemberID = payload.MemberID
		item.Files = payload.Files
		item.Steered = payload.Steered
		item.Aside = payload.Aside
	case store.ItemToolCall:
		toolCall := decodeToolCall(record.Payload)
		item.ToolCall = &toolCall
	case store.ItemPlan:
		json.Unmarshal([]byte(record.Payload), &item.Plan)
		if item.Plan == nil {
			item.Plan = []api.PlanEntry{}
		}
	case store.ItemTakeover:
		item.Takeover = toAPITakeover(record.Payload)
	case store.ItemOrigin:
		item.Origin = &api.TurnOrigin{}
		json.Unmarshal([]byte(record.Payload), item.Origin)
	case store.ItemHandoff:
		item.Handoff = &api.Handoff{}
		json.Unmarshal([]byte(record.Payload), item.Handoff)
	case store.ItemBotMessage:
		item.BotMessage = &api.BotMessage{}
		json.Unmarshal([]byte(record.Payload), item.BotMessage)
	case store.ItemApproval, store.ItemQuestion, store.ItemSignIn:
		item.Card = toAPICard(record.Payload)
	case store.ItemConnection:
		card := decodeConnectionCard(record.Payload).ConnectionCard
		item.Connection = &card
	case store.ItemComputer:
		card := decodeComputerCard(record.Payload).ComputerCard
		item.Computer = &card
	case store.ItemSecret:
		card := decodeSecretCard(record.Payload).SecretCard
		item.Secret = &card
	}
	return item
}

func decodeToolCall(payload string) api.ToolCall {
	toolCall := newToolCall("")
	json.Unmarshal([]byte(payload), &toolCall)
	if toolCall.Diffs == nil {
		toolCall.Diffs = []api.Diff{}
	}
	if toolCall.Locations == nil {
		toolCall.Locations = []string{}
	}
	return toolCall
}

func encode(value any) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func firstNonEmpty(preferred string, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}

func (service *Service) publishDelta(sessionID string, itemID string, text string) {
	service.options.Publisher.Publish(api.Event{Type: api.EventItemDelta, SessionID: sessionID, ItemID: itemID, Text: text})
}
