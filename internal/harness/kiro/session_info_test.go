package kiro

import (
	"encoding/json"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func infoEvent(t *testing.T, update string) (harness.Event, bool) {
	t.Helper()
	return sessionInfoEvent("s1", json.RawMessage(update))
}

func TestContextUsageIsReadFromSessionInfo(t *testing.T) {
	event, known := infoEvent(t, `{"sessionUpdate":"session_info_update","_meta":{"kiro":{"contextUsage":{"usagePercentage":17.8519},"kind":"context_usage","usagePercentage":17.8519}}}`)

	if !known || event.Kind != harness.EventContextUsage || event.ContextPercent != 17.8519 || event.HarnessSessionID != "s1" {
		t.Fatalf("unexpected event %+v (%v)", event, known)
	}
}

func TestATurnsCreditsAreAddedUp(t *testing.T) {
	event, known := infoEvent(t, `{"sessionUpdate":"session_info_update","_meta":{"kiro":{"promptTurnSummaries":[{"unit":"credit","unitPlural":"credits","usage":0.38},{"unit":"credit","usage":0.12},{"unit":"token","usage":900}],"elapsedTime":6478,"status":"success","kind":"turn_completion"}}}`)

	if !known || event.Kind != harness.EventTurnCost || event.Credits != 0.5 {
		t.Fatalf("expected 0.5 credits, got %+v (%v)", event, known)
	}
}

func TestACompletedSummaryMeansKiroCompacted(t *testing.T) {
	event, known := infoEvent(t, `{"sessionUpdate":"session_info_update","_meta":{"kiro":{"kind":"summarization_completed","conversationSummary":"…","truncated":false}}}`)

	if !known || event.Kind != harness.EventCompacted {
		t.Fatalf("expected a compaction, got %+v (%v)", event, known)
	}
}

func TestOtherSessionInfoIsIgnored(t *testing.T) {
	for _, update := range []string{
		`{"sessionUpdate":"session_info_update","_meta":{"kiro":{"kind":"session_usage","credits":[{"usage":48.4,"unit":"credit"}]}}}`,
		`{"sessionUpdate":"session_info_update","_meta":{"kiro":{"focus":{"status":"idle"},"kind":"focus_update"}}}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hi"}}`,
	} {
		if event, known := infoEvent(t, update); known {
			t.Fatalf("expected %s ignored, got %+v", update, event)
		}
	}
}
