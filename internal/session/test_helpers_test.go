package session

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func pendingTakeover(t *testing.T, test fixture, sessionID string) api.Item {
	t.Helper()
	if _, err := test.service.RequestTakeover(context.Background(), soloTakeover(sessionID, "Sign in to GitHub")); err != nil {
		t.Fatalf("request takeover: %v", err)
	}
	requests := itemsOfKind(turnFinishes(t, test, sessionID), api.ItemTakeover)
	if len(requests) != 1 {
		t.Fatalf("expected one takeover item, got %d", len(requests))
	}
	return requests[0]
}

func soloTakeover(sessionID string, reason string) TakeoverRequest {
	return TakeoverRequest{ChatSessionID: sessionID, BotSessionID: sessionID, Reason: reason}
}

func promptCount(fake *fakeHarness) int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.prompts)
}

func lastPrompt(fake *fakeHarness) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.prompts[len(fake.prompts)-1].Text
}
