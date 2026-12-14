package computer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type changeLog struct {
	mutex   sync.Mutex
	changed []string
}

func (log *changeLog) record(botID string) {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	log.changed = append(log.changed, botID)
}

func (log *changeLog) count() int {
	log.mutex.Lock()
	defer log.mutex.Unlock()
	return len(log.changed)
}

func listen(fake *fakeDocker) *changeLog {
	log := &changeLog{}
	fake.computer.SetDesktopListener(log.record)
	return log
}

func (fake *fakeDocker) reportAwake(botIDs string) {
	os.WriteFile(filepath.Join(fake.state, "tick"), []byte(botIDs), 0o600)
}

func TestAStartedDesktopIsAwakeAndAnnouncedOnce(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	log := listen(fake)

	fake.computer.Desktop(context.Background(), "bot1", "token1")
	fake.computer.Desktop(context.Background(), "bot1", "token1")

	if !fake.computer.IsAwake("bot1") || log.count() != 1 {
		t.Fatalf("expected bot1 awake and one announcement, got %v and %d", fake.computer.IsAwake("bot1"), log.count())
	}
}

func TestAttachingToASleepingDesktopSaysItIsSleeping(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	err := fake.computer.Attach(context.Background(), "bot1", "token1")

	if !errors.Is(err, ErrComputerSleeping) || fake.computer.IsAwake("bot1") {
		t.Fatalf("expected the sleeping answer, got %v", err)
	}
}

func TestAttachingToAnAwakeDesktopKeepsItAwake(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	fake.computer.Desktop(context.Background(), "bot1", "token1")

	err := fake.computer.Attach(context.Background(), "bot1", "token1")

	if err != nil || !fake.computer.IsAwake("bot1") {
		t.Fatalf("expected an awake attach, got %v", err)
	}
}

func TestAttachingWhileTheComputerIsStoppedSaysItIsSleeping(t *testing.T) {
	fake := newFakeDocker(t)
	fake.existing(false, fake.computer.spec())

	err := fake.computer.Attach(context.Background(), "bot1", "token1")

	if !errors.Is(err, ErrComputerSleeping) || fake.calledWith("start") || fake.calledWith("exec") {
		t.Fatalf("expected the sleeping answer without starting anything, got %v and calls %v", err, fake.calls())
	}
}

func TestATickTakesTheAwakeDesktopsFromTheComputer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	log := listen(fake)
	fake.reportAwake("bot1\nbot2\n")
	fake.computer.tickDesktops(context.Background())

	fake.reportAwake("bot1\n")
	fake.computer.tickDesktops(context.Background())

	if !fake.computer.IsAwake("bot1") || fake.computer.IsAwake("bot2") {
		t.Fatal("expected bot1 awake and bot2 asleep")
	}
	if log.count() != 3 {
		t.Fatalf("expected two wakes and one sleep announced, got %d", log.count())
	}
	if !fake.calledWith("exec miko-computer-test miko-desktop tick 15") {
		t.Fatalf("expected a tick with the idle minutes, got %v", fake.calls())
	}
}

func TestATickNeverStartsAStoppedComputer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	fake.computer.Desktop(context.Background(), "bot1", "token1")
	fake.existing(false, fake.computer.spec())

	fake.computer.tickDesktops(context.Background())

	if fake.computer.IsAwake("bot1") || fake.calledWith("start") {
		t.Fatalf("expected everything asleep and nothing started, got calls %v", fake.calls())
	}
}

func TestADesktopWokenDuringATickIsNotPutBackToSleep(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	tickStarted := time.Now()
	fake.computer.Desktop(context.Background(), "bot1", "token1")

	fake.computer.replaceAwake(nil, tickStarted)

	if !fake.computer.IsAwake("bot1") {
		t.Fatal("a desktop woken after the tick began must stay awake")
	}
}

func TestATickKeepsTheListedBotsAwake(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	fake.computer.SetKeepAwake(func(context.Context) []string { return []string{"bot1", "bad id; rm", "bot2"} })

	fake.computer.tickDesktops(context.Background())

	if !fake.calledWith("exec miko-computer-test miko-desktop tick 15 bot1 bot2") {
		t.Fatalf("expected the valid bots passed to the tick, got %v", fake.calls())
	}
}
