package kiro

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const fakeAgentVariable = "MIKO_FAKE_ACP_AGENT"

func TestMain(m *testing.M) {
	if os.Getenv(fakeAgentVariable) == "1" {
		runFakeAgent()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runFakeAgent() {
	input := bufio.NewReader(os.Stdin)
	write := func(message map[string]any) {
		encoded, _ := json.Marshal(message)
		os.Stdout.Write(append(encoded, '\n'))
	}
	update := func(sessionID string, fields map[string]any) {
		write(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": sessionID, "update": fields}})
	}
	chunk := func(sessionID string, text string) {
		update(sessionID, map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": text}})
	}
	for {
		line, err := input.ReadBytes('\n')
		if err != nil {
			return
		}
		var message struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Params struct {
				SessionID string `json:"sessionId"`
			} `json:"params"`
		}
		json.Unmarshal(line, &message)
		reply := func(result any) {
			write(map[string]any{"jsonrpc": "2.0", "id": message.ID, "result": result})
		}
		switch message.Method {
		case "initialize":
			reply(map[string]any{"protocolVersion": 1, "agentCapabilities": map[string]any{"loadSession": true}})
		case "session/new":
			reply(map[string]any{"sessionId": "fake-session"})
		case "session/load":
			chunk(message.Params.SessionID, "replayed history")
			reply(map[string]any{})
		case "session/prompt":
			sessionID := message.Params.SessionID
			update(sessionID, map[string]any{"sessionUpdate": "agent_thought_chunk", "content": map[string]any{"type": "text", "text": "thinking"}})
			update(sessionID, map[string]any{
				"sessionUpdate": "tool_call", "toolCallId": "call-1", "title": "Write File", "kind": "edit", "status": "in_progress",
				"rawInput": map[string]any{"path": "/work/hello.txt", "text": "hi"},
			})
			write(map[string]any{"jsonrpc": "2.0", "id": 99, "method": "session/request_permission", "params": map[string]any{
				"sessionId": sessionID,
				"toolCall":  map[string]any{"toolCallId": "call-1"},
				"options": []map[string]any{
					{"optionId": "accept", "kind": "allow_once"},
					{"optionId": "always-accept", "kind": "allow_always"},
					{"optionId": "reject", "kind": "reject_once"},
				},
			}})
			update(sessionID, map[string]any{
				"sessionUpdate": "tool_call_update", "toolCallId": "call-1", "status": "completed",
				"rawOutput": map[string]any{"message": "Created hello.txt"},
				"content":   []map[string]any{{"type": "diff", "path": "file:///work/hello.txt", "oldText": "", "newText": "hi"}},
			})
			update(sessionID, map[string]any{"sessionUpdate": "tool_call", "toolCallId": "call-2", "title": "Run Command", "kind": "execute", "status": "pending", "rawInput": map[string]any{"command": "ls -la"}})
			update(sessionID, map[string]any{"sessionUpdate": "plan", "entries": []map[string]any{{"content": "Write the file", "status": "completed", "priority": "high"}}})
			chunk(sessionID, "Hel")
			chunk(sessionID, "lo")
			reply(map[string]any{"stopReason": "end_turn"})
		case "":
			fmt.Fprintf(os.Stderr, "permission answer %s\n", message.Result)
		}
	}
}

type collectedEvents struct {
	mutex  sync.Mutex
	events []harness.Event
}

func (collected *collectedEvents) listen(event harness.Event) {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	collected.events = append(collected.events, event)
}

func (collected *collectedEvents) text(kind harness.EventKind) string {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	var builder strings.Builder
	for _, event := range collected.events {
		if event.Kind == kind {
			builder.WriteString(event.Text)
		}
	}
	return builder.String()
}

func (collected *collectedEvents) ofKind(kind harness.EventKind) []harness.Event {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	var matching []harness.Event
	for _, event := range collected.events {
		if event.Kind == kind {
			matching = append(matching, event)
		}
	}
	return matching
}

type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (locked *lockedBuffer) Write(data []byte) (int, error) {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.Write(data)
}

func (locked *lockedBuffer) String() string {
	locked.mutex.Lock()
	defer locked.mutex.Unlock()
	return locked.buffer.String()
}

func startFakeKiro(t *testing.T) (*Kiro, *collectedEvents, *lockedBuffer) {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	events := &collectedEvents{}
	logs := &lockedBuffer{}
	kiro := New(Options{Command: os.Args[0], Arguments: []string{}, Logs: logs, Listener: events.listen})
	t.Cleanup(func() { kiro.Close(context.Background()) })
	return kiro, events, logs
}

func TestPromptStreamsTheAgentsReply(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)
	ctx := context.Background()
	sessionID, err := kiro.NewSession(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("new session: %v", err)
	}

	stopReason, err := kiro.Prompt(ctx, sessionID, "hi")
	if err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if stopReason != harness.StopEndTurn {
		t.Fatalf("expected end_turn, got %q", stopReason)
	}
	if events.text(harness.EventTextDelta) != "Hello" || events.text(harness.EventThoughtDelta) != "thinking" {
		t.Fatalf("unexpected text %q and thought %q", events.text(harness.EventTextDelta), events.text(harness.EventThoughtDelta))
	}
}

func TestToolCallsArriveAsEvents(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, t.TempDir())

	kiro.Prompt(ctx, sessionID, "hi")

	toolCalls := events.ofKind(harness.EventToolCall)
	if len(toolCalls) != 3 {
		t.Fatalf("expected 3 tool call events, got %d", len(toolCalls))
	}
	created, finished, command := toolCalls[0].ToolCall, toolCalls[1].ToolCall, toolCalls[2].ToolCall
	if created.Title != "Write File" || created.Kind != "edit" || !strings.Contains(created.Input, `"path": "/work/hello.txt"`) {
		t.Fatalf("unexpected first event %+v", created)
	}
	if finished.Status != "completed" || finished.Output != "Created hello.txt" || len(finished.Diffs) != 1 || finished.Diffs[0].Path != "/work/hello.txt" {
		t.Fatalf("unexpected update %+v", finished)
	}
	if command.Input != "ls -la" {
		t.Fatalf("expected the command as input, got %q", command.Input)
	}
	plans := events.ofKind(harness.EventPlan)
	if len(plans) != 1 || plans[0].Plan[0].Content != "Write the file" {
		t.Fatalf("unexpected plan events %+v", plans)
	}
}

func TestPermissionRequestsAreAlwaysAllowed(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, t.TempDir())

	kiro.Prompt(ctx, sessionID, "hi")

	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(logs.String(), "permission answer") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.Contains(logs.String(), `"optionId":"always-accept"`) {
		t.Fatalf("expected the always-allow option, got %q", logs.String())
	}
}

func TestResumingHidesTheReplayedHistory(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)

	if err := kiro.ResumeSession(context.Background(), "old-session", t.TempDir()); err != nil {
		t.Fatalf("resume: %v", err)
	}

	if len(events.ofKind(harness.EventTextDelta)) != 0 {
		t.Fatalf("expected no streamed text during replay, got %q", events.text(harness.EventTextDelta))
	}
}
