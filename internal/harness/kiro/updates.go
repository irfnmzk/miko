package kiro

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

func translateUpdate(harnessSessionID string, raw json.RawMessage) (harness.Event, bool) {
	var update acp.SessionUpdate
	if err := json.Unmarshal(raw, &update); err != nil {
		return harness.Event{}, false
	}
	event := harness.Event{HarnessSessionID: harnessSessionID}
	switch update.Kind {
	case acp.UpdateAgentMessageChunk, acp.UpdateAgentThoughtChunk:
		text, isText := textOf(update.Content)
		if !isText {
			return harness.Event{}, false
		}
		event.Kind = harness.EventTextDelta
		if update.Kind == acp.UpdateAgentThoughtChunk {
			event.Kind = harness.EventThoughtDelta
		}
		event.Text = text
	case acp.UpdateToolCall, acp.UpdateToolCallUpdate:
		var toolCall acp.ToolCallUpdate
		if err := json.Unmarshal(raw, &toolCall); err != nil || toolCall.ToolCallID == "" {
			return harness.Event{}, false
		}
		event.Kind = harness.EventToolCall
		event.ToolCall = translateToolCall(toolCall)
	case acp.UpdatePlan:
		var plan acp.PlanUpdate
		if err := json.Unmarshal(raw, &plan); err != nil {
			return harness.Event{}, false
		}
		event.Kind = harness.EventPlan
		event.Plan = make([]harness.PlanEntry, 0, len(plan.Entries))
		for _, entry := range plan.Entries {
			event.Plan = append(event.Plan, harness.PlanEntry{Content: entry.Content, Status: entry.Status, Priority: entry.Priority})
		}
	default:
		return harness.Event{}, false
	}
	return event, true
}

func textOf(raw json.RawMessage) (string, bool) {
	var block acp.ContentBlock
	if err := json.Unmarshal(raw, &block); err != nil || block.Type != "text" {
		return "", false
	}
	return block.Text, true
}

func translateToolCall(update acp.ToolCallUpdate) *harness.ToolCall {
	toolCall := &harness.ToolCall{
		ID:     update.ToolCallID,
		Title:  update.Title,
		Kind:   update.Kind,
		Status: update.Status,
		Input:  describeInput(update.RawInput),
		Output: describeOutput(update.RawOutput),
	}
	var texts []string
	for _, content := range update.Content {
		switch content.Type {
		case "diff":
			if content.Path == "" {
				continue
			}
			diff := harness.Diff{Path: strings.TrimPrefix(content.Path, "file://"), NewText: content.NewText}
			if content.OldText != nil {
				diff.OldText = *content.OldText
			}
			toolCall.Diffs = append(toolCall.Diffs, diff)
		case "content":
			if content.Content.Type == "text" && content.Content.Text != "" {
				texts = append(texts, content.Content.Text)
			}
		}
	}
	if toolCall.Output == "" && len(texts) > 0 {
		toolCall.Output = strings.Join(texts, "\n")
	}
	for _, location := range update.Locations {
		if location.Path != "" {
			toolCall.Locations = append(toolCall.Locations, location.Path)
		}
	}
	return toolCall
}

func describeInput(raw json.RawMessage) string {
	if fields, isObject := objectOf(raw); isObject {
		if command, isString := fields["command"].(string); isString {
			return command
		}
	}
	return indented(raw)
}

func describeOutput(raw json.RawMessage) string {
	if fields, isObject := objectOf(raw); isObject {
		for _, key := range []string{"output", "message"} {
			if text, isString := fields[key].(string); isString && text != "" {
				return text
			}
		}
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	return indented(raw)
}

func objectOf(raw json.RawMessage) (map[string]any, bool) {
	var fields map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, false
	}
	return fields, true
}

func indented(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" || string(trimmed) == "{}" {
		return ""
	}
	var buffer bytes.Buffer
	if json.Indent(&buffer, trimmed, "", "  ") != nil {
		return string(trimmed)
	}
	return buffer.String()
}
