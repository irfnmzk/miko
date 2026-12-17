package inbox

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mutex   sync.Mutex
	pending []func()
}

func (clock *fakeClock) afterFunc(delay time.Duration, run func()) func() bool {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	clock.pending = append(clock.pending, run)
	return func() bool { return true }
}

func (clock *fakeClock) fire() {
	clock.mutex.Lock()
	pending := clock.pending
	clock.pending = nil
	clock.mutex.Unlock()
	for _, run := range pending {
		run()
	}
}

type started struct {
	sessionID string
	trigger   string
	text      string
}

type fixture struct {
	clock   *fakeClock
	inbox   *Service
	busy    bool
	started []started
}

func newFixture() *fixture {
	test := &fixture{clock: &fakeClock{}}
	test.inbox = NewService(Options{
		MainChat:  func(context.Context, string) (string, error) { return "main-1", nil },
		IsRunning: func(string) bool { return test.busy },
		StartTurn: func(_ context.Context, sessionID string, trigger string, text string) {
			test.started = append(test.started, started{sessionID, trigger, text})
		},
		AfterFunc: test.clock.afterFunc,
	})
	return test
}

func TestEventsThatArriveTogetherWakeTheMainChatOnce(t *testing.T) {
	test := newFixture()

	test.inbox.Wake("bot-1", "[Pricing](task:a1) is now Ready.")
	test.inbox.Wake("bot-1", "Message from your thread for [Pricing](task:a1):\nDone, see the page.")
	test.clock.fire()

	if len(test.started) != 1 || test.started[0].sessionID != "main-1" || test.started[0].trigger != Trigger {
		t.Fatalf("expected one turn in the main chat, got %+v", test.started)
	}
	if !strings.Contains(test.started[0].text, "- [Pricing](task:a1) is now Ready.\n- Message from your thread") {
		t.Fatalf("expected both events in order, got %q", test.started[0].text)
	}
}

func TestEventsWaitWhileTheMainChatIsBusy(t *testing.T) {
	test := newFixture()
	test.busy = true

	test.inbox.Wake("bot-1", "[Pricing](task:a1) is now Ready.")
	test.clock.fire()
	test.inbox.Wake("bot-1", "[Docs](task:b2) is blocked.")
	test.busy = false
	test.clock.fire()

	if len(test.started) != 1 || !strings.Contains(test.started[0].text, "Ready") || !strings.Contains(test.started[0].text, "blocked") {
		t.Fatalf("expected both events in one turn after the busy turn, got %+v", test.started)
	}
}

func TestQuietNotesRideAlongOrWaitForTheNextTurn(t *testing.T) {
	test := newFixture()

	test.inbox.Note("bot-1", "The user marked [Pricing](task:a1) done.")
	test.clock.fire()
	if len(test.started) != 0 {
		t.Fatal("a quiet note must not wake the main chat")
	}
	test.inbox.Wake("bot-1", "[Docs](task:b2) is blocked.")
	test.clock.fire()

	if len(test.started) != 1 || !strings.Contains(test.started[0].text, "The user marked") {
		t.Fatalf("expected the quiet note in the woken turn, got %+v", test.started)
	}
	if notes := test.inbox.TakeNotes("bot-1"); len(notes) != 0 {
		t.Fatalf("expected the note delivered once, got %v", notes)
	}
}

func TestTakeNotesHandsOverQuietNotesOnce(t *testing.T) {
	test := newFixture()
	test.inbox.Note("bot-1", "The user started [Docs](task:b2).")

	first := test.inbox.TakeNotes("bot-1")
	second := test.inbox.TakeNotes("bot-1")

	if len(first) != 1 || len(second) != 0 {
		t.Fatalf("got %v then %v", first, second)
	}
}
