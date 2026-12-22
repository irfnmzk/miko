package claude

import (
	"encoding/json"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func messageOf(t *testing.T, value any) streamMessage {
	t.Helper()
	encoded, _ := json.Marshal(value)
	var message streamMessage
	if err := json.Unmarshal(encoded, &message); err != nil {
		t.Fatalf("decode message: %v", err)
	}
	return message
}

func TestTodoWriteBecomesAPlanAndNotAToolCall(t *testing.T) {
	translate := newTranslator("s1")
	input := `{"todos":[{"content":"Read the docs","status":"completed","activeForm":"Reading"},{"content":"Fix it","status":"in_progress","activeForm":"Fixing"}]}`

	events := translate.events(messageOf(t, assistantToolUse("todo-1", "TodoWrite", input)))
	results := translate.events(messageOf(t, toolResult("todo-1", "ok", false)))

	if len(events) != 1 || events[0].Kind != harness.EventPlan || len(events[0].Plan) != 2 || events[0].Plan[1].Status != "in_progress" {
		t.Fatalf("events = %+v", events)
	}
	if len(results) != 0 {
		t.Fatalf("expected no tool result for the plan, got %+v", results)
	}
}

func TestToolTitlesNameWhatTheToolDoes(t *testing.T) {
	cases := map[string]struct{ name, input, title, kind string }{
		"computer read": {"mcp__computer__read", `{"path":"notes.md"}`, "Read notes.md", "read"},
		"web search":    {"WebSearch", `{"query":"go 1.26 release"}`, "Search the web go 1.26 release", "search"},
		"web fetch":     {"WebFetch", `{"url":"https://go.dev"}`, "Fetch https://go.dev", "fetch"},
		"bot tool":      {"mcp__miko__set_job", `{"job":"x"}`, "set_job", "other"},
	}
	for label, example := range cases {
		events := newTranslator("s1").events(messageOf(t, assistantToolUse("t", example.name, example.input)))
		if len(events) != 1 || events[0].ToolCall.Title != example.title || events[0].ToolCall.Kind != example.kind {
			t.Errorf("%s: events = %+v", label, events)
		}
	}
}

func TestSubagentMessagesStayOutOfTheChat(t *testing.T) {
	message := textDelta("inner thoughts")
	message["parent_tool_use_id"] = "agent-1"

	if events := newTranslator("s1").events(messageOf(t, message)); len(events) != 0 {
		t.Fatalf("expected nothing, got %+v", events)
	}
}

func TestThinkingStreamsAsThoughts(t *testing.T) {
	message := map[string]any{"type": "stream_event", "parent_tool_use_id": nil, "event": map[string]any{
		"type": "content_block_delta", "delta": map[string]any{"type": "thinking_delta", "thinking": "hmm"},
	}}

	events := newTranslator("s1").events(messageOf(t, message))

	if len(events) != 1 || events[0].Kind != harness.EventThoughtDelta || events[0].Text != "hmm" {
		t.Fatalf("events = %+v", events)
	}
}

func TestACompactBoundaryMarksTheChatCompacted(t *testing.T) {
	events := newTranslator("s1").events(messageOf(t, map[string]any{"type": "system", "subtype": "compact_boundary"}))

	if len(events) != 1 || events[0].Kind != harness.EventCompacted {
		t.Fatalf("events = %+v", events)
	}
}

func TestAToolImageShowsAsItsTextWithoutClaudesSavedFilePath(t *testing.T) {
	translate := newTranslator("s1")
	translate.events(messageOf(t, assistantToolUse("t1", "mcp__miko__computer_act", `{}`)))
	content := []map[string]any{{"type": "text", "text": "Your screen now:"}, {"type": "text", "text": "[Image: source: /home/someone/.claude/projects/x/1.png]"}}
	result := map[string]any{"type": "user", "parent_tool_use_id": nil, "message": map[string]any{
		"content": []map[string]any{{"type": "tool_result", "tool_use_id": "t1", "content": content}},
	}}

	events := translate.events(messageOf(t, result))

	if len(events) != 1 || events[0].ToolCall.Output != "Your screen now:" {
		t.Fatalf("events = %+v", events)
	}
}
