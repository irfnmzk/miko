package claude

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	mcpPrefix     = "mcp__"
	savedImageTag = "[Image: source: "
	toolTodoWrite = "TodoWrite"
	toolWebSearch = "WebSearch"
	toolWebFetch  = "WebFetch"
	statusRunning = "in_progress"
	statusDone    = "completed"
	statusFailed  = "failed"
)

var builtInTools = []string{toolWebSearch, toolWebFetch, toolTodoWrite}

func splitToolName(name string) (string, string) {
	rest, isMCP := strings.CutPrefix(name, mcpPrefix)
	if !isMCP {
		return "", name
	}
	server, tool, found := strings.Cut(rest, "__")
	if !found {
		return "", name
	}
	return server, tool
}

func startedToolCall(block contentBlock) *harness.ToolCall {
	server, tool := splitToolName(block.Name)
	call := &harness.ToolCall{ID: block.ID, Status: statusRunning}
	switch {
	case server == machinetools.ServerName:
		call.Title = machinetools.Title(tool, block.Input)
		call.Kind = machinetools.KindOf(tool)
		call.Input = machinetools.Input(tool, block.Input, "")
		if target := machinetools.PathOf(block.Input); target != "" {
			call.Locations = []string{target}
		}
	case tool == toolWebSearch:
		call.Title = titleWith("Search the web", fieldOf(block.Input, "query"))
		call.Kind = "search"
		call.Input = indented(block.Input)
	case tool == toolWebFetch:
		call.Title = titleWith("Fetch", fieldOf(block.Input, "url"))
		call.Kind = "fetch"
		call.Input = indented(block.Input)
	default:
		call.Title = tool
		call.Kind = "other"
		call.Input = indented(block.Input)
	}
	return call
}

func finishedToolCall(started harness.ToolCall, block contentBlock) *harness.ToolCall {
	finished := started
	finished.Status = statusDone
	if block.IsError {
		finished.Status = statusFailed
	}
	finished.Output = resultText(block.Content)
	return &finished
}

func resultText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var blocks []contentBlock
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	parts := []string{}
	for _, block := range blocks {
		if block.Type == blockText && block.Text != "" && !strings.HasPrefix(block.Text, savedImageTag) {
			parts = append(parts, block.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func titleWith(action string, subject string) string {
	if subject == "" {
		return action
	}
	return action + " " + subject
}

func fieldOf(raw json.RawMessage, name string) string {
	var fields map[string]any
	if json.Unmarshal(raw, &fields) != nil {
		return ""
	}
	value, _ := fields[name].(string)
	return value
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

type todo struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	ActiveForm string `json:"activeForm"`
}

func planOf(input json.RawMessage) []harness.PlanEntry {
	var fields struct {
		Todos []todo `json:"todos"`
	}
	json.Unmarshal(input, &fields)
	plan := make([]harness.PlanEntry, 0, len(fields.Todos))
	for _, item := range fields.Todos {
		plan = append(plan, harness.PlanEntry{Content: item.Content, Status: item.Status})
	}
	return plan
}
