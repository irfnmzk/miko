package session

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type recordingHooks struct {
	noHooks
	mutex sync.Mutex
	turns []Turn
}

func (hooks *recordingHooks) PreparePrompt(_ context.Context, turn Turn, prompt harness.Prompt) harness.Prompt {
	hooks.mutex.Lock()
	defer hooks.mutex.Unlock()
	hooks.turns = append(hooks.turns, turn)
	return prompt
}

func (hooks *recordingHooks) last() Turn {
	hooks.mutex.Lock()
	defer hooks.mutex.Unlock()
	return hooks.turns[len(hooks.turns)-1]
}

func botChat(t *testing.T, test fixture) store.Session {
	t.Helper()
	chat, err := test.service.CreateBotChat(context.Background(), t.TempDir(), "Bot", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create bot chat: %v", err)
	}
	return chat
}

func sendAndWait(t *testing.T, test fixture, sessionID string, text string) {
	t.Helper()
	if _, err := test.service.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: text}); err != nil {
		t.Fatalf("send: %v", err)
	}
	turnFinishes(t, test, sessionID)
}

func TestAfterKiroCompactsTheNextTurnIsFresh(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	hooks := &recordingHooks{}
	test.service.SetHooks(hooks)
	chat := botChat(t, test)
	sendAndWait(t, test, chat.ID, "first")
	record, _ := test.store.Session(context.Background(), chat.ID)
	sendAndWait(t, test, chat.ID, "second")
	beforeCompaction := hooks.last().Fresh

	test.service.HandleHarnessEvent(harness.Event{HarnessSessionID: record.HarnessSessionID, Kind: harness.EventCompacted})
	sendAndWait(t, test, chat.ID, "third")
	afterCompaction := hooks.last().Fresh
	sendAndWait(t, test, chat.ID, "fourth")

	if beforeCompaction || !afterCompaction || hooks.last().Fresh {
		t.Fatalf("expected only the turn after compaction to be fresh, got %v %v %v", beforeCompaction, afterCompaction, hooks.last().Fresh)
	}
}

func TestTheContextPercentIsSaved(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	chat := botChat(t, test)
	sendAndWait(t, test, chat.ID, "hi")
	record, _ := test.store.Session(context.Background(), chat.ID)

	test.service.HandleHarnessEvent(harness.Event{HarnessSessionID: record.HarnessSessionID, Kind: harness.EventContextUsage, ContextPercent: 63})

	saved, _ := test.store.Session(context.Background(), chat.ID)
	if saved.ContextPercent != 63 {
		t.Fatalf("expected 63, got %v", saved.ContextPercent)
	}
}

func idleFixture(t *testing.T, percent float64, idle time.Duration, location string) (fixture, *fakeHarness, string) {
	t.Helper()
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	test.service.options.Now = func() time.Time { return now }
	var sessionID string
	if location == LocationBot {
		sessionID = botChat(t, test).ID
	} else {
		created, _ := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationScratch})
		sessionID = created.ID
	}
	sendAndWait(t, test, sessionID, "earlier")
	record, _ := test.store.Session(context.Background(), sessionID)
	test.store.SetContextPercent(context.Background(), record.HarnessSessionID, percent)
	now = now.Add(idle)
	return test, fake, sessionID
}

func newSessionCount(fake *fakeHarness) int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.newSessions
}

func TestAFullBotChatIdleForHoursStartsAFreshKiroSession(t *testing.T) {
	test, fake, sessionID := idleFixture(t, 55, 7*time.Hour, LocationBot)

	sendAndWait(t, test, sessionID, "back again")

	if newSessionCount(fake) != 2 {
		t.Fatalf("expected a second kiro session, got %d", newSessionCount(fake))
	}
	record, _ := test.store.Session(context.Background(), sessionID)
	if record.ContextPercent != 0 {
		t.Fatalf("a fresh session starts with an empty context, got %v", record.ContextPercent)
	}
}

func TestABotChatKeepsItsKiroSessionWhenRecentOrSmall(t *testing.T) {
	cases := []struct {
		name    string
		percent float64
		idle    time.Duration
	}{
		{"recent and full", 80, time.Hour},
		{"idle but small", 20, 10 * time.Hour},
	}
	for _, testCase := range cases {
		test, fake, sessionID := idleFixture(t, testCase.percent, testCase.idle, LocationBot)
		sendAndWait(t, test, sessionID, "back again")
		if newSessionCount(fake) != 1 {
			t.Errorf("%s: expected the session resumed, got %d new sessions", testCase.name, newSessionCount(fake))
		}
	}
}

func TestACodingSessionIsNeverRestartedForBeingIdle(t *testing.T) {
	test, fake, sessionID := idleFixture(t, 90, 24*time.Hour, LocationScratch)

	sendAndWait(t, test, sessionID, "back again")

	if newSessionCount(fake) != 1 {
		t.Fatalf("expected the coding session resumed, got %d new sessions", newSessionCount(fake))
	}
}
