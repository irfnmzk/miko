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
	chunk := func(sessionID string, text string) {
		write(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{
			"sessionId": sessionID,
			"update":    map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": text}},
		}})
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
			write(map[string]any{"jsonrpc": "2.0", "id": 99, "method": "session/request_permission", "params": map[string]any{
				"sessionId": message.Params.SessionID,
				"options":   []map[string]any{{"optionId": "allow", "kind": "allow_once"}, {"optionId": "no", "kind": "reject_once"}},
			}})
			chunk(message.Params.SessionID, "Hel")
			chunk(message.Params.SessionID, "lo")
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

func (collected *collectedEvents) text() string {
	collected.mutex.Lock()
	defer collected.mutex.Unlock()
	var builder strings.Builder
	for _, event := range collected.events {
		builder.WriteString(event.Text)
	}
	return builder.String()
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

	if err := kiro.Prompt(ctx, sessionID, "hi"); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if events.text() != "Hello" {
		t.Fatalf("expected Hello, got %q", events.text())
	}
}

func TestPermissionRequestsAreRejectedUntilApprovalsExist(t *testing.T) {
	kiro, _, logs := startFakeKiro(t)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, t.TempDir())

	kiro.Prompt(ctx, sessionID, "hi")

	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(logs.String(), "permission answer") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.Contains(logs.String(), `"optionId":"no"`) {
		t.Fatalf("expected the reject option, got %q", logs.String())
	}
}

func TestResumingHidesTheReplayedHistory(t *testing.T) {
	kiro, events, _ := startFakeKiro(t)

	if err := kiro.ResumeSession(context.Background(), "old-session", t.TempDir()); err != nil {
		t.Fatalf("resume: %v", err)
	}

	if events.text() != "" {
		t.Fatalf("expected no streamed text during replay, got %q", events.text())
	}
}
