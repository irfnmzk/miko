package bot

import (
	"context"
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
