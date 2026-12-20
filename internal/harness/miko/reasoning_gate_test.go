package miko

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func reasoningChunk(text string) string {
	return fmt.Sprintf(`{"choices":[{"delta":{"reasoning_content":%q}}]}`, text)
}

func thoughtText(fixture *agentFixture) string {
	var text strings.Builder
	for _, event := range fixture.eventsOf(harness.EventThoughtDelta) {
		text.WriteString(event.Text)
	}
	return text.String()
}

func TestAPlaceholderReasoningStreamAddsNoThought(t *testing.T) {
	reply := []string{textChunk("All done."), reasoningChunk(".."), reasoningChunk(". …"), finishChunk("stop")}
	fixture := newAgentFixture(t, reply)
	sessionID := fixture.newSession(t)

	if _, err := fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "hi"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if thoughts := fixture.eventsOf(harness.EventThoughtDelta); len(thoughts) != 0 {
		t.Fatalf("expected no thought, got %+v", thoughts)
	}
}

func TestReasoningThatStartsWithDotsStreamsWholeOnceRealTextArrives(t *testing.T) {
	reply := []string{reasoningChunk("..."), reasoningChunk("Let me "), reasoningChunk("check."), textChunk("Checked."), finishChunk("stop")}
	fixture := newAgentFixture(t, reply)
	sessionID := fixture.newSession(t)

	if _, err := fixture.agent.Prompt(context.Background(), sessionID, harness.Prompt{Text: "hi"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	if got := thoughtText(fixture); got != "...Let me check." {
		t.Fatalf("got thought %q", got)
	}
}
