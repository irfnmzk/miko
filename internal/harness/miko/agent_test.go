package miko

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type agentFixture struct {
	agent    *Agent
	store    *store.Store
	machine  *memoryMachine
	endpoint *scriptedEndpoint
	mutex    sync.Mutex
	events   []harness.Event
	onEvent  func(harness.Event)
}

func newAgentFixture(t *testing.T, replies ...[]string) *agentFixture {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	fixture := &agentFixture{store: database, machine: newMemoryMachine(), endpoint: newScriptedEndpoint(t, replies...)}
	ctx := context.Background()
	now := time.Now()
	database.CreateModelEndpoint(ctx, store.ModelEndpoint{ID: "open", Name: "OpenRouter", BaseURL: fixture.endpoint.server.URL, CreatedAt: now})
	database.ReplaceEndpointModels(ctx, "open", []store.EndpointModel{{
		ModelID: "qwen/coder", Name: "Qwen Coder", ContextLength: 100000, Tools: true, Pinned: true,
	}})
	fixture.agent = New(Options{
		Store: database,
		Endpoint: func(context.Context, string) (Access, error) {
			return Access{Name: "OpenRouter", BaseURL: fixture.endpoint.server.URL, APIKey: "key"}, nil
		},
		Machines: func(context.Context, string) (harness.Machine, error) { return fixture.machine, nil },
		Listener: fixture.record,
	})
	return fixture
}

func (fixture *agentFixture) record(event harness.Event) {
	fixture.mutex.Lock()
	fixture.events = append(fixture.events, event)
	onEvent := fixture.onEvent
	fixture.mutex.Unlock()
	if onEvent != nil {
		onEvent(event)
	}
}

func (fixture *agentFixture) eventsOf(kind harness.EventKind) []harness.Event {
	fixture.mutex.Lock()
	defer fixture.mutex.Unlock()
	var matching []harness.Event
	for _, event := range fixture.events {
		if event.Kind == kind {
			matching = append(matching, event)
		}
	}
	return matching
}

func (fixture *agentFixture) newSession(t *testing.T) string {
	t.Helper()
	id, err := fixture.agent.NewSession(context.Background(), harness.Setup{Cwd: "/home/bot"})
	if err != nil {
		t.Fatalf("new session: %v", err)
	}
	return id
}

func TestAPromptRunsToolsUntilTheModelAnswers(t *testing.T) {
	writeCall := append(toolCallChunks("call_1", "write", `{"path":"hello.txt","content":"hi"}`), finishChunk("tool_calls"))
	answer := []string{textChunk("Done, "), textChunk("wrote it."), finishChunk("stop")}
	fixture := newAgentFixture(t, writeCall, answer)
	sessionID := fixture.newSession(t)

	stop, err := fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "write hello"})

	if err != nil || stop != harness.StopEndTurn {
		t.Fatalf("prompt ended with %q, %v", stop, err)
	}
	if fixture.machine.file("/home/bot/hello.txt") != "hi" {
		t.Fatalf("the file was not written")
	}
	second := fixture.endpoint.request(1)
	if !containsAll(second, `"role":"tool"`, `"tool_call_id":"call_1"`, "Successfully wrote to hello.txt") {
		t.Fatalf("the tool result was not sent back: %s", second)
	}
	toolEvents := fixture.eventsOf(harness.EventToolCall)
	if len(toolEvents) != 2 || toolEvents[1].ToolCall.Status != statusCompleted {
		t.Fatalf("expected a started and a completed tool call, got %+v", toolEvents)
	}
	costs := fixture.eventsOf(harness.EventTurnCost)
	if len(costs) != 1 || costs[0].Cost != 0.004 {
		t.Fatalf("expected one cost of 0.004 dollars, got %+v", costs)
	}
}

func TestTheChatHistorySurvivesARestart(t *testing.T) {
	fixture := newAgentFixture(t,
		[]string{textChunk("first"), finishChunk("stop")},
		[]string{textChunk("second"), finishChunk("stop")},
	)
	sessionID := fixture.newSession(t)
	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "one"})

	restarted := New(fixture.agent.options)
	if err := restarted.ResumeSession(context.Background(), sessionID, harness.Setup{Cwd: "/home/bot"}); err != nil {
		t.Fatalf("resume: %v", err)
	}
	restarted.Prompt(context.Background(), sessionID, harness.Prompt{Text: "two"})

	if !containsAll(fixture.endpoint.request(1), `"content":"one"`, `"content":"first"`, `"content":"two"`) {
		t.Fatalf("the second request lost the history: %s", fixture.endpoint.request(1))
	}
}

func TestCommandCodeReusesTheMikoSessionID(t *testing.T) {
	fixture := newAgentFixture(t,
		[]string{textChunk("first"), finishChunk("stop")},
		[]string{textChunk("second"), finishChunk("stop")},
		[]string{textChunk("third"), finishChunk("stop")},
	)
	fixture.agent.options.Endpoint = func(context.Context, string) (Access, error) {
		return Access{
			Name:          "CommandCode",
			BaseURL:       fixture.endpoint.server.URL,
			APIKey:        "key",
			SessionHeader: "CommandCode-Session-Id",
		}, nil
	}
	first := fixture.newSession(t)
	if _, err := fixture.agent.Prompt(context.Background(), first, harness.Prompt{Text: "one"}); err != nil {
		t.Fatalf("first prompt: %v", err)
	}
	restarted := New(fixture.agent.options)
	if err := restarted.ResumeSession(context.Background(), first, harness.Setup{Cwd: "/home/bot"}); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if _, err := restarted.Prompt(context.Background(), first, harness.Prompt{Text: "two"}); err != nil {
		t.Fatalf("second prompt: %v", err)
	}
	second := fixture.newSession(t)
	if _, err := fixture.agent.Prompt(context.Background(), second, harness.Prompt{Text: "three"}); err != nil {
		t.Fatalf("third prompt: %v", err)
	}

	if got := fixture.endpoint.header(0, "CommandCode-Session-Id"); got != first {
		t.Fatalf("first request session ID = %q, want %q", got, first)
	}
	if got := fixture.endpoint.header(1, "CommandCode-Session-Id"); got != first {
		t.Fatalf("second request session ID = %q, want %q", got, first)
	}
	if second == first {
		t.Fatal("new conversation reused the earlier session ID")
	}
	if got := fixture.endpoint.header(2, "CommandCode-Session-Id"); got != second {
		t.Fatalf("new conversation session ID = %q, want %q", got, second)
	}
}

func TestToolCallsCutOffByTheOutputLimitAreNotRun(t *testing.T) {
	cutOff := append(toolCallChunks("call_1", "bash", `{"command":"rm -rf build"}`), finishChunk("length"))
	fixture := newAgentFixture(t, cutOff, []string{textChunk("ok"), finishChunk("stop")})
	sessionID := fixture.newSession(t)

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "clean"})

	if len(fixture.machine.commands) != 0 {
		t.Fatalf("a cut-off command ran: %v", fixture.machine.commands)
	}
	if !strings.Contains(fixture.endpoint.request(1), "hit the output token limit") {
		t.Fatalf("the model was not told why: %s", fixture.endpoint.request(1))
	}
}

func TestUnknownToolsAreReportedToTheModel(t *testing.T) {
	unknown := append(toolCallChunks("call_1", "teleport", `{}`), finishChunk("tool_calls"))
	fixture := newAgentFixture(t, unknown, []string{textChunk("sorry"), finishChunk("stop")})
	sessionID := fixture.newSession(t)

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "go"})

	if !strings.Contains(fixture.endpoint.request(1), "Tool teleport not found") {
		t.Fatalf("the model was not told: %s", fixture.endpoint.request(1))
	}
}

func TestTheRequestCarriesTheSystemPromptAndTools(t *testing.T) {
	fixture := newAgentFixture(t, []string{textChunk("hi"), finishChunk("stop")})
	sessionID := fixture.newSession(t)

	fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "hello"})

	var request chatRequest
	json.Unmarshal([]byte(fixture.endpoint.request(0)), &request)
	if request.Model != "qwen/coder" || request.Messages[0].Role != roleSystem || len(request.Tools) != 4 {
		t.Fatalf("unexpected request: model %q, first role %q, %d tools", request.Model, request.Messages[0].Role, len(request.Tools))
	}
	if !containsAll(request.Messages[0].text(), "<tools>", "- edit:", "<web>", "propose_connection", "<cwd>\n/home/bot\n</cwd>", "Qwen Coder (id: qwen/coder, provider: OpenRouter)") {
		t.Fatalf("unexpected system prompt: %s", request.Messages[0].text())
	}
}

func TestCompactingKeepsRecentMessagesAndSummarizesTheRest(t *testing.T) {
	fixture := newAgentFixture(t, []string{textChunk("## Goal\nship it"), finishChunk("stop")})
	sessionID := fixture.newSession(t)
	var history []chatMessage
	for index := 0; index < 30; index++ {
		history = append(history, userMessage(harness.Prompt{Text: strings.Repeat("words ", 2000)}))
		history = append(history, chatMessage{Role: roleAssistant, Content: textContent("noted")})
	}
	fixture.agent.appendMessages(context.Background(), sessionID, history...)

	if err := fixture.agent.RunCommand(context.Background(), sessionID, compactName); err != nil {
		t.Fatalf("compact: %v", err)
	}

	kept, _ := fixture.agent.history(context.Background(), sessionID)
	if len(kept) >= len(history) || !strings.Contains(kept[0].text(), "<summary>\n## Goal\nship it\n</summary>") {
		t.Fatalf("expected a summary first and fewer messages, got %d messages starting %q", len(kept), kept[0].text())
	}
	if len(fixture.eventsOf(harness.EventCompacted)) != 1 {
		t.Fatalf("expected a compacted event")
	}
}

func TestCutPointNeverSeparatesAToolResultFromItsCall(t *testing.T) {
	history := []chatMessage{
		userMessage(harness.Prompt{Text: strings.Repeat("a", 200000)}),
		{Role: roleAssistant, ToolCalls: []toolCall{{ID: "1"}}},
		toolResultMessage("1", strings.Repeat("b", 100000)),
		{Role: roleAssistant, Content: textContent("done")},
	}

	cut := cutPoint(history, 0)

	if history[cut].Role == roleTool {
		t.Fatalf("cut at a tool result")
	}
}
