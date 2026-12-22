package codex

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

type translator struct {
	sessionID  string
	running    map[string]harness.ToolCall
	turnTokens int
}

func newTranslator(sessionID string) *translator {
	return &translator{sessionID: sessionID, running: map[string]harness.ToolCall{}}
}

func (translate *translator) event(kind harness.EventKind) harness.Event {
	return harness.Event{HarnessSessionID: translate.sessionID, Kind: kind}
}

func (translate *translator) beginTurn() {
	translate.turnTokens = 0
}

func (translate *translator) endTurn() int {
	tokens := translate.turnTokens
	translate.turnTokens = 0
	return tokens
}

func (translate *translator) textDelta(kind harness.EventKind, delta string) []harness.Event {
	if delta == "" {
		return nil
	}
	event := translate.event(kind)
	event.Text = delta
	return []harness.Event{event}
}

func (translate *translator) plan(steps []planStep) []harness.Event {
	event := translate.event(harness.EventPlan)
	event.Plan = make([]harness.PlanEntry, 0, len(steps))
	for _, step := range steps {
		status := step.Status
		if status == planInProgress {
			status = planStatusInProgress
		}
		event.Plan = append(event.Plan, harness.PlanEntry{Content: step.Step, Status: status})
	}
	return []harness.Event{event}
}

func (translate *translator) tokens(usage *tokenUsage) []harness.Event {
	if usage == nil {
		return nil
	}
	translate.turnTokens += usage.Last.TotalTokens
	if usage.ContextWindow <= 0 || usage.Last.TotalTokens <= 0 {
		return nil
	}
	event := translate.event(harness.EventContextUsage)
	event.ContextPercent = float64(usage.Last.TotalTokens) / float64(usage.ContextWindow) * 100
	return []harness.Event{event}
}

func (translate *translator) itemStarted(item threadItem) []harness.Event {
	if item.Type != itemMCPToolCall {
		return nil
	}
	call := startedToolCall(item)
	translate.running[item.ID] = *call
	event := translate.event(harness.EventToolCall)
	event.ToolCall = call
	return []harness.Event{event}
}

func (translate *translator) itemCompleted(item threadItem) []harness.Event {
	switch item.Type {
	case itemContextCompaction:
		return []harness.Event{translate.event(harness.EventCompacted)}
	case itemMCPToolCall:
		started, found := translate.running[item.ID]
		if !found {
			started = *startedToolCall(item)
		}
		delete(translate.running, item.ID)
		event := translate.event(harness.EventToolCall)
		event.ToolCall = finishedToolCall(started, item)
		return []harness.Event{event}
	}
	return nil
}

func (translate *translator) unfinishedTools() []harness.Event {
	events := []harness.Event{}
	for id, started := range translate.running {
		finished := started
		finished.Status = statusFailed
		event := translate.event(harness.EventToolCall)
		event.ToolCall = &finished
		events = append(events, event)
		delete(translate.running, id)
	}
	return events
}

func startedToolCall(item threadItem) *harness.ToolCall {
	call := &harness.ToolCall{ID: item.ID, Status: statusRunning}
	if item.Server == machinetools.ServerName {
		call.Title = machinetools.Title(item.Tool, item.Arguments)
		call.Kind = machinetools.KindOf(item.Tool)
		call.Input = machinetools.Input(item.Tool, item.Arguments, "")
		if target := machinetools.PathOf(item.Arguments); target != "" {
			call.Locations = []string{target}
		}
		return call
	}
	call.Title = item.Tool
	call.Kind = "other"
	call.Input = indented(item.Arguments)
	return call
}

func finishedToolCall(started harness.ToolCall, item threadItem) *harness.ToolCall {
	finished := started
	finished.Status = statusDone
	if item.Status == toolFailed || item.Error != nil {
		finished.Status = statusFailed
	}
	if item.Error != nil {
		finished.Output = item.Error.Message
		return &finished
	}
	finished.Output = resultText(item.Result)
	return &finished
}

func resultText(result *toolResult) string {
	if result == nil {
		return ""
	}
	parts := []string{}
	for _, content := range result.Content {
		if content.Type == inputTypeText && content.Text != "" {
			parts = append(parts, content.Text)
		}
	}
	return strings.Join(parts, "\n")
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
