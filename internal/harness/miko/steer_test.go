package miko

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestAMessageSentDuringATurnReachesTheModelAfterTheToolRound(t *testing.T) {
	writeCall := append(toolCallChunks("call_1", "write", `{"path":"hello.txt","content":"hi"}`), finishChunk("tool_calls"))
	answer := []string{textChunk("Done."), finishChunk("stop")}
	fixture := newAgentFixture(t, writeCall, answer)
	sessionID := fixture.newSession(t)
	steered := false
	fixture.onEvent = func(event harness.Event) {
		if event.Kind == harness.EventToolCall && !steered {
			steered = true
			fixture.agent.Steer(context.Background(), sessionID, "name it greeting.txt")
		}
	}

	if _, err := fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "write hello"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	second := fixture.endpoint.request(1)
	toolResult := strings.Index(second, `"tool_call_id":"call_1"`)
	steer := strings.Index(second, "name it greeting.txt")
	if toolResult < 0 || steer < toolResult {
		t.Fatalf("expected the message after the tool result: %s", second)
	}
	if untaken := fixture.agent.TakeBackSteers(context.Background(), sessionID); len(untaken) != 0 {
		t.Fatalf("expected the steer taken, got %v back", untaken)
	}
}
