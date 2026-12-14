package bot

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
)

type fakeDesktops struct {
	mutex   sync.Mutex
	awake   map[string]bool
	release chan struct{}
}

func (desktops *fakeDesktops) wake(ctx context.Context, botID string, token string) error {
	if desktops.release != nil {
		<-desktops.release
	}
	desktops.mutex.Lock()
	defer desktops.mutex.Unlock()
	desktops.awake[botID] = true
	return nil
}

func (desktops *fakeDesktops) isAwake(botID string) bool {
	desktops.mutex.Lock()
	defer desktops.mutex.Unlock()
	return desktops.awake[botID]
}

func withFakeDesktops(test fixture, release chan struct{}) *fakeDesktops {
	desktops := &fakeDesktops{awake: map[string]bool{}, release: release}
	test.bots.options.Screen.Wake = desktops.wake
	test.bots.options.Screen.Awake = desktops.isAwake
	return desktops
}

func computerOf(t *testing.T, test fixture, botID string) api.ComputerState {
	t.Helper()
	bots, err := test.bots.List(context.Background())
	if err != nil {
		t.Fatalf("list bots: %v", err)
	}
	for _, listed := range bots {
		if listed.ID == botID {
			return listed.Computer
		}
	}
	t.Fatalf("bot %s not listed", botID)
	return ""
}

func TestABotsComputerSleepsUntilItIsWoken(t *testing.T) {
	test := newFixture(t)
	withFakeDesktops(test, nil)
	created := createBot(t, test)
	before := computerOf(t, test, created.ID)

	err := test.bots.WakeComputer(context.Background(), created.ID)

	if before != api.ComputerSleeping || err != nil || computerOf(t, test, created.ID) != api.ComputerAwake {
		t.Fatalf("expected sleeping then awake, got %s, %v, %s", before, err, computerOf(t, test, created.ID))
	}
}

func TestAComputerShowsWakingWhileItStarts(t *testing.T) {
	test := newFixture(t)
	release := make(chan struct{})
	withFakeDesktops(test, release)
	created := createBot(t, test)
	done := make(chan error, 1)

	go func() { done <- test.bots.WakeComputer(context.Background(), created.ID) }()
	waitForComputer(t, test, created.ID, api.ComputerWaking)
	close(release)

	if err := <-done; err != nil {
		t.Fatalf("wake: %v", err)
	}
	if state := computerOf(t, test, created.ID); state != api.ComputerAwake {
		t.Fatalf("expected awake after waking, got %s", state)
	}
}

func waitForComputer(t *testing.T, test fixture, botID string, want api.ComputerState) {
	t.Helper()
	for range 400 {
		if computerOf(t, test, botID) == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("computer never became %s", want)
}

func takeoverCards(t *testing.T, test fixture, sessionID string) int {
	t.Helper()
	count := 0
	for _, item := range items(t, test, sessionID) {
		if item.Kind == api.ItemTakeover {
			count++
		}
	}
	return count
}

func TestATakeoverRequestWakesTheComputerBeforeTheCardAppears(t *testing.T) {
	test := newFixture(t)
	desktops := withFakeDesktops(test, nil)
	created := createBot(t, test)
	cardsWhileWaking := -1
	test.bots.options.Screen.Wake = func(ctx context.Context, botID string, token string) error {
		cardsWhileWaking = takeoverCards(t, test, created.SessionID)
		return desktops.wake(ctx, botID, token)
	}

	_, err := callTool(t, test, created.ID, "request_takeover", map[string]any{"reason": "Sign in to GitHub"})

	if err != nil || cardsWhileWaking != 0 || takeoverCards(t, test, created.SessionID) != 1 {
		t.Fatalf("expected the wake before the card, got %v, %d cards while waking", err, cardsWhileWaking)
	}
	if computerOf(t, test, created.ID) != api.ComputerAwake {
		t.Fatal("expected the computer awake under the card")
	}
}

func TestATakeoverCardStillAppearsWhenTheComputerCannotWake(t *testing.T) {
	test := newFixture(t)
	withFakeDesktops(test, nil)
	test.bots.options.Screen.Wake = func(context.Context, string, string) error { return errors.New("docker is not running") }
	created := createBot(t, test)

	_, err := callTool(t, test, created.ID, "request_takeover", map[string]any{"reason": "Sign in to GitHub"})

	if err != nil || takeoverCards(t, test, created.SessionID) != 1 {
		t.Fatalf("expected the card anyway, got %v", err)
	}
}
