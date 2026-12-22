package antigravity

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	toolUpdateSteps   = "update_steps"
	mcpToolPrefix     = "mcp_"
	summaryArgument   = "toolSummary"
	stepDone          = "done"
	toolStatusPending = "pending"
	statusRunning     = "in_progress"
	statusDone        = "completed"
	statusFailed      = "failed"
)

type translator struct {
	sessionID   string
	serverNames []string
	running     map[string]harness.ToolCall
}

func newTranslator(sessionID string) *translator {
	return &translator{sessionID: sessionID, running: map[string]harness.ToolCall{}}
}

type toolUpdate struct {
	ToolCallID string                `json:"toolCallId"`
	Name       string                `json:"name"`
	Status     string                `json:"status"`
	Args       json.RawMessage       `json:"args"`
	RawInput   json.RawMessage       `json:"rawInput"`
	RawOutput  json.RawMessage       `json:"rawOutput"`
	Content    []acp.ToolCallContent `json:"content"`
}

type stepsInput struct {
	Steps []struct {
		Title  string `json:"title"`
		Status string `json:"status"`
	} `json:"steps"`
}

func (current *session) handleUpdate(raw json.RawMessage) []harness.Event {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.translate.update(raw)
}

func (translate *translator) event(kind harness.EventKind) harness.Event {
	return harness.Event{HarnessSessionID: translate.sessionID, Kind: kind}
}

func (translate *translator) update(raw json.RawMessage) []harness.Event {
	var update acp.SessionUpdate
	if json.Unmarshal(raw, &update) != nil {
		return nil
	}
	switch update.Kind {
	case acp.UpdateAgentMessageChunk:
		return translate.text(harness.EventTextDelta, update.Content)
	case acp.UpdateAgentThoughtChunk:
		return translate.text(harness.EventThoughtDelta, update.Content)
	case acp.UpdateToolCall, acp.UpdateToolCallUpdate:
		var tool toolUpdate
		if json.Unmarshal(raw, &tool) != nil || tool.ToolCallID == "" {
			return nil
		}
		return translate.tool(tool)
	case acp.UpdateUsage:
		var usage acp.UsageUpdate
		if json.Unmarshal(raw, &usage) != nil || usage.Size <= 0 {
			return nil
		}
		event := translate.event(harness.EventContextUsage)
		event.ContextPercent = float64(usage.Used) / float64(usage.Size) * 100
		return []harness.Event{event}
	}
	return nil
}

func (translate *translator) text(kind harness.EventKind, raw json.RawMessage) []harness.Event {
	var block acp.ContentBlock
	if json.Unmarshal(raw, &block) != nil || block.Type != "text" || block.Text == "" {
		return nil
	}
	event := translate.event(kind)
	event.Text = block.Text
	return []harness.Event{event}
}

func (translate *translator) tool(update toolUpdate) []harness.Event {
	if update.Name == toolUpdateSteps {
		return translate.plan(update)
	}
	call, known := translate.running[update.ToolCallID]
	if !known {
		call = translate.startedTool(update)
	}
	call.Status = statusOf(update.Status)
	if output := outputOf(update); output != "" {
		call.Output = output
	}
	if call.Status == statusDone || call.Status == statusFailed {
		delete(translate.running, update.ToolCallID)
	} else {
		translate.running[update.ToolCallID] = call
	}
	event := translate.event(harness.EventToolCall)
	event.ToolCall = &call
	return []harness.Event{event}
}

func (translate *translator) startedTool(update toolUpdate) harness.ToolCall {
	arguments := withoutSummary(firstPresent(update.Args, update.RawInput))
	server, tool := translate.splitToolName(update.Name)
	call := harness.ToolCall{ID: update.ToolCallID}
	if server == machinetools.ServerName {
		call.Title = machinetools.Title(tool, arguments)
		call.Kind = machinetools.KindOf(tool)
		call.Input = machinetools.Input(tool, arguments, "")
		if target := machinetools.PathOf(arguments); target != "" {
			call.Locations = []string{target}
		}
		return call
	}
	call.Title = tool
	call.Kind = "other"
	call.Input = indented(arguments)
	return call
}

func (translate *translator) splitToolName(name string) (string, string) {
	rest, isMCP := strings.CutPrefix(name, mcpToolPrefix)
	if !isMCP {
		return "", name
	}
	for _, server := range translate.serverNames {
		if tool, found := strings.CutPrefix(rest, server+"_"); found {
			return server, tool
		}
	}
	return "", name
}

func (translate *translator) plan(update toolUpdate) []harness.Event {
	var input stepsInput
	if json.Unmarshal(firstPresent(update.Args, update.RawInput), &input) != nil || len(input.Steps) == 0 {
		return nil
	}
	event := translate.event(harness.EventPlan)
	for _, step := range input.Steps {
		status := step.Status
		if status == stepDone {
			status = statusDone
		}
		event.Plan = append(event.Plan, harness.PlanEntry{Content: step.Title, Status: status})
	}
	return []harness.Event{event}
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

func statusOf(status string) string {
	switch status {
	case statusDone, statusFailed:
		return status
	}
	return statusRunning
}

func outputOf(update toolUpdate) string {
	var text string
	if json.Unmarshal(update.RawOutput, &text) == nil && text != "" {
		return text
	}
	parts := []string{}
	for _, content := range update.Content {
		if content.Type == "content" && content.Content.Type == "text" && content.Content.Text != "" {
			parts = append(parts, content.Content.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func firstPresent(values ...json.RawMessage) json.RawMessage {
	for _, value := range values {
		if trimmed := bytes.TrimSpace(value); len(trimmed) > 0 && string(trimmed) != "null" {
			return value
		}
	}
	return nil
}

func withoutSummary(raw json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return raw
	}
	if _, found := fields[summaryArgument]; !found {
		return raw
	}
	delete(fields, summaryArgument)
	cleaned, err := json.Marshal(fields)
	if err != nil {
		return raw
	}
	return cleaned
}

func serverNamesOf(servers []harness.ToolServer) []string {
	names := []string{}
	for _, server := range servers {
		names = append(names, server.Name)
	}
	return names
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
