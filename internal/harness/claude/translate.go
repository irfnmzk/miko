package claude

import (
	"encoding/json"

	"github.com/irfnmzk/miko/internal/harness"
)

type translator struct {
	sessionID     string
	running       map[string]harness.ToolCall
	plans         map[string]bool
	contextWindow int
	contextTokens int
	lastModel     string
}

func newTranslator(sessionID string) *translator {
	return &translator{sessionID: sessionID, running: map[string]harness.ToolCall{}, plans: map[string]bool{}}
}

func (translate *translator) event(kind harness.EventKind) harness.Event {
	return harness.Event{HarnessSessionID: translate.sessionID, Kind: kind}
}

func (translate *translator) events(message streamMessage) []harness.Event {
	if message.ParentToolUseID != nil {
		return nil
	}
	switch message.Type {
	case typeStreamEvent:
		return translate.streamEvents(message.Event)
	case typeAssistant:
		return translate.assistantEvents(message.Message)
	case typeUser:
		return translate.toolResults(message.Message)
	case typeSystem:
		if message.Subtype == subtypeCompactBound {
			return []harness.Event{translate.event(harness.EventCompacted)}
		}
	}
	return nil
}

func (translate *translator) streamEvents(raw json.RawMessage) []harness.Event {
	var event streamEvent
	if json.Unmarshal(raw, &event) != nil {
		return nil
	}
	switch event.Type {
	case eventContentDelta:
		return translate.deltaEvents(event.Delta)
	case eventMessageStart:
		if event.Message != nil && event.Message.Usage != nil {
			translate.contextTokens = event.Message.Usage.contextTokens()
			return translate.contextEvents()
		}
	}
	return nil
}

func (translate *translator) deltaEvents(delta eventDelta) []harness.Event {
	switch {
	case delta.Type == deltaText && delta.Text != "":
		event := translate.event(harness.EventTextDelta)
		event.Text = delta.Text
		return []harness.Event{event}
	case delta.Type == deltaThinking && delta.Thinking != "":
		event := translate.event(harness.EventThoughtDelta)
		event.Text = delta.Thinking
		return []harness.Event{event}
	}
	return nil
}

func (translate *translator) assistantEvents(raw json.RawMessage) []harness.Event {
	var body messageBody
	var blocks []contentBlock
	if json.Unmarshal(raw, &body) != nil || json.Unmarshal(body.Content, &blocks) != nil {
		return nil
	}
	if body.Model != "" {
		translate.lastModel = body.Model
	}
	events := []harness.Event{}
	for _, block := range blocks {
		if block.Type != blockToolUse {
			continue
		}
		events = append(events, translate.toolStarted(block))
	}
	return events
}

func (translate *translator) toolStarted(block contentBlock) harness.Event {
	if _, tool := splitToolName(block.Name); tool == toolTodoWrite {
		translate.plans[block.ID] = true
		event := translate.event(harness.EventPlan)
		event.Plan = planOf(block.Input)
		return event
	}
	call := startedToolCall(block)
	translate.running[block.ID] = *call
	event := translate.event(harness.EventToolCall)
	event.ToolCall = call
	return event
}

func (translate *translator) toolResults(raw json.RawMessage) []harness.Event {
	var body messageBody
	var blocks []contentBlock
	if json.Unmarshal(raw, &body) != nil || json.Unmarshal(body.Content, &blocks) != nil {
		return nil
	}
	events := []harness.Event{}
	for _, block := range blocks {
		if block.Type != blockToolResult || translate.plans[block.ToolUseID] {
			continue
		}
		started, found := translate.running[block.ToolUseID]
		if !found {
			continue
		}
		delete(translate.running, block.ToolUseID)
		event := translate.event(harness.EventToolCall)
		event.ToolCall = finishedToolCall(started, block)
		events = append(events, event)
	}
	return events
}

func (translate *translator) rememberWindow(usage map[string]modelUsage) {
	if current, found := usage[translate.lastModel]; found && current.ContextWindow > 0 {
		translate.contextWindow = current.ContextWindow
		return
	}
	for _, model := range usage {
		translate.contextWindow = max(translate.contextWindow, model.ContextWindow)
	}
}

func (translate *translator) contextEvents() []harness.Event {
	if translate.contextWindow <= 0 || translate.contextTokens <= 0 {
		return nil
	}
	event := translate.event(harness.EventContextUsage)
	event.ContextPercent = float64(translate.contextTokens) / float64(translate.contextWindow) * 100
	return []harness.Event{event}
}

func (translate *translator) unfinishedTools(status string) []harness.Event {
	events := []harness.Event{}
	for id, started := range translate.running {
		finished := started
		finished.Status = status
		event := translate.event(harness.EventToolCall)
		event.ToolCall = &finished
		events = append(events, event)
		delete(translate.running, id)
	}
	return events
}
