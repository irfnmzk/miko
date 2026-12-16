package computer

import (
	"context"
	"testing"
	"time"
)

type testClock struct {
	now time.Time
}

func (clock *testClock) read() time.Time {
	return clock.now
}

func newIdleComputer(t *testing.T) (*fakeDocker, *testClock) {
	t.Helper()
	fake := newFakeDocker(t)
	clock := &testClock{now: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)}
	options := testOptions()
	options.Now = clock.read
	fake.computer = New(options)
	fake.running()
	fake.computer.Ensure(context.Background())
	return fake, clock
}

func TestAComputerUnusedForThirtyMinutesIsStopped(t *testing.T) {
	fake, clock := newIdleComputer(t)
	clock.now = clock.now.Add(31 * time.Minute)

	stopped := fake.computer.stopIfIdle(context.Background())

	if !stopped || !fake.calledWith("stop --time 5 miko-computer-test") {
		t.Fatalf("expected the idle computer stopped, got %v", fake.calls())
	}
}

func TestARecentlyUsedComputerKeepsRunning(t *testing.T) {
	fake, clock := newIdleComputer(t)
	clock.now = clock.now.Add(29 * time.Minute)
	fake.computer.ReadFile(context.Background(), "/home/miko/notes.txt")
	clock.now = clock.now.Add(29 * time.Minute)

	stopped := fake.computer.stopIfIdle(context.Background())

	if stopped || fake.calledWith("stop") {
		t.Fatalf("expected the computer kept running, got %v", fake.calls())
	}
}

func TestAStandaloneComputerIsNeverStoppedByMiko(t *testing.T) {
	clock := &testClock{now: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)}
	standalone := New(Options{Standalone: true, Now: clock.read})
	clock.now = clock.now.Add(time.Hour)

	if standalone.isIdle() {
		t.Fatal("a standalone computer must never count as idle")
	}
}

func TestAComputerStoppedForIdlenessStartsAgainOnTheNextUse(t *testing.T) {
	fake, clock := newIdleComputer(t)
	clock.now = clock.now.Add(31 * time.Minute)
	fake.computer.stopIfIdle(context.Background())

	fake.computer.ReadFile(context.Background(), "/home/miko/notes.txt")

	if !fake.calledWith("start miko-computer-test") {
		t.Fatalf("expected the computer started again, got %v", fake.calls())
	}
}

func TestAnIdleComputerSavesFirstAndStaysUpWhenTheSaveFails(t *testing.T) {
	fake, clock := newIdleComputer(t)
	saves := 0
	fake.computer.options.BeforeStop = func(context.Context) bool {
		saves++
		return false
	}
	clock.now = clock.now.Add(31 * time.Minute)

	stopped := fake.computer.stopIfIdle(context.Background())

	if stopped || saves != 1 || fake.calledWith("stop") {
		t.Fatalf("expected a save attempt and no stop, got stopped=%v after %d saves", stopped, saves)
	}
}
