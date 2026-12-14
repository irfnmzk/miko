package kiro

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestTheContextPercentIsFoundUnderItsKnownNames(t *testing.T) {
	cases := map[string]float64{
		`{"sessionId":"s","contextUsagePercentage":42.5}`:              42.5,
		`{"sessionId":"s","metadata":{"context_usage_percentage":61}}`: 61,
		`{"sessionId":"s","usage":{"context":{"usagePercentage":7}}}`:  7,
		`{"sessionId":"s","conversation":{"usage_percentage":88.1}}`:   88.1,
	}
	for raw, want := range cases {
		got, found := contextPercentOf(json.RawMessage(raw))
		if !found || got != want {
			t.Errorf("%s: got %v %v, want %v", raw, got, found, want)
		}
	}
}

func TestMetadataWithoutAContextPercentIsIgnored(t *testing.T) {
	if _, found := contextPercentOf(json.RawMessage(`{"sessionId":"s","meteringUsage":{"credits":0.2}}`)); found {
		t.Fatal("expected no context percent")
	}
}

func TestCompactionAndContextNoticesBecomeEvents(t *testing.T) {
	var events []harness.Event
	kiro := New(Options{Logs: io.Discard, Listener: func(event harness.Event) { events = append(events, event) }})

	kiro.HandleNotification(methodCompactionStatus, json.RawMessage(`{"sessionId":"s1","status":"completed"}`))
	kiro.HandleNotification(methodMetadata, json.RawMessage(`{"sessionId":"s1","contextUsagePercentage":55}`))

	if len(events) != 2 || events[0].Kind != harness.EventCompacted || events[0].HarnessSessionID != "s1" {
		t.Fatalf("unexpected events %+v", events)
	}
	if events[1].Kind != harness.EventContextUsage || events[1].ContextPercent != 55 {
		t.Fatalf("unexpected context event %+v", events[1])
	}
}
