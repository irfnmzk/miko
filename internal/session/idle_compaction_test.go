package session

import (
	"context"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
)

func TestABotChatIdleForHalfAnHourIsCompactedOnce(t *testing.T) {
	test, fake, _ := idleFixture(t, 30, 31*time.Minute, LocationBot)

	test.service.CompactIdleBotChats(context.Background())
	test.service.CompactIdleBotChats(context.Background())

	if fake.commandCount() != 1 || fake.commands[0] != "compact" {
		t.Fatalf("expected one compact, got %v", fake.commands)
	}
}

func TestTheTurnAfterAnIdleCompactionIsFresh(t *testing.T) {
	test, _, sessionID := idleFixture(t, 30, 31*time.Minute, LocationBot)
	hooks := &recordingHooks{}
	test.service.SetHooks(hooks)

	test.service.CompactIdleBotChats(context.Background())
	sendAndWait(t, test, sessionID, "back again")

	if !hooks.last().Fresh {
		t.Fatal("expected the turn after an idle compaction to be fresh")
	}
}

func TestOnlyIdleAndFilledBotChatsAreCompacted(t *testing.T) {
	cases := []struct {
		name     string
		percent  float64
		idle     time.Duration
		location string
	}{
		{"recent", 60, 10 * time.Minute, LocationBot},
		{"nearly empty", 10, 2 * time.Hour, LocationBot},
		{"coding session", 60, 2 * time.Hour, LocationScratch},
	}
	for _, testCase := range cases {
		test, fake, _ := idleFixture(t, testCase.percent, testCase.idle, testCase.location)
		test.service.CompactIdleBotChats(context.Background())
		if fake.commandCount() != 0 {
			t.Errorf("%s: expected no compact, got %v", testCase.name, fake.commands)
		}
	}
}

func TestABotChatIsCompactedAgainAfterANewTurnAndAnotherIdleStretch(t *testing.T) {
	test, fake, sessionID := idleFixture(t, 30, 31*time.Minute, LocationBot)
	test.service.CompactIdleBotChats(context.Background())

	sendAndWait(t, test, sessionID, "back again")
	record, _ := test.store.Session(context.Background(), sessionID)
	test.store.SetContextPercent(context.Background(), record.HarnessSessionID, 30)
	later := test.service.options.Now().Add(31 * time.Minute)
	test.service.options.Now = func() time.Time { return later }
	test.service.CompactIdleBotChats(context.Background())

	if fake.commandCount() != 2 {
		t.Fatalf("expected a second compact, got %v", fake.commands)
	}
}

func TestAMessageSentDuringCompactionWaitsForIt(t *testing.T) {
	test, fake, sessionID := idleFixture(t, 30, 31*time.Minute, LocationBot)
	gate := make(chan struct{})
	fake.mutex.Lock()
	fake.commandGate = gate
	fake.mutex.Unlock()
	compacted := make(chan struct{})
	go func() {
		test.service.CompactIdleBotChats(context.Background())
		close(compacted)
	}()
	waitUntil(t, func() bool { return fake.commandCount() == 1 })

	sent := make(chan error, 1)
	go func() {
		_, err := test.service.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: "hello"})
		sent <- err
	}()
	select {
	case err := <-sent:
		t.Fatalf("the message should wait for the compaction, got %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(gate)
	<-compacted

	if err := <-sent; err != nil {
		t.Fatalf("send after compaction: %v", err)
	}
	turnFinishes(t, test, sessionID)
}

func TestACompactionDoesNotStartWhileATurnRuns(t *testing.T) {
	test, fake, sessionID := idleFixture(t, 30, 31*time.Minute, LocationBot)
	fake.release = make(chan struct{})
	if _, err := test.service.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: "busy"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	record, _ := test.store.Session(context.Background(), sessionID)
	record.UpdatedAt = test.service.options.Now().Add(-time.Hour)

	test.service.compactIdleChat(context.Background(), record)
	close(fake.release)
	turnFinishes(t, test, sessionID)

	if fake.commandCount() != 0 {
		t.Fatalf("expected no compact during a turn, got %v", fake.commands)
	}
}
