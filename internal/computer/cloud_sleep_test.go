package computer

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type recordingRunner struct {
	commands []string
}

func (recording *recordingRunner) run(_ context.Context, _ io.Reader, _ io.Writer, arguments []string) (string, error) {
	recording.commands = append(recording.commands, strings.Join(arguments, " "))
	return "", nil
}

func (recording *recordingRunner) start(context.Context, io.Reader, []string, io.Writer, func()) (func() error, error) {
	return func() error { return nil }, nil
}

func (recording *recordingRunner) dial(context.Context, string) (net.Conn, error) {
	return nil, errRunnerClosed
}

func (recording *recordingRunner) installed() bool { return true }

func (recording *recordingRunner) close() {}

func newCloudComputer(t *testing.T) (*Computer, *recordingRunner, *testClock, *int) {
	t.Helper()
	clock := &testClock{now: time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)}
	slept := 0
	cloud := New(Options{
		Standalone: true, Now: clock.read, IdleAfter: 10 * time.Minute,
		Wake:      func(context.Context, Progress) error { return nil },
		Connected: func() bool { return true },
		Sleep: func(context.Context) error {
			slept++
			return nil
		},
	})
	recording := &recordingRunner{}
	cloud.runner = recording
	return cloud, recording, clock, &slept
}

func TestAnIdleCloudComputerStopsItselfAndFallsAsleep(t *testing.T) {
	cloud, recording, clock, slept := newCloudComputer(t)
	clock.now = clock.now.Add(11 * time.Minute)

	if !cloud.stopIfIdle(t.Context()) || *slept != 1 {
		t.Fatalf("slept %d times", *slept)
	}
	if len(recording.commands) != 1 || recording.commands[0] != "sudo --non-interactive kill 1" {
		t.Fatalf("got %v", recording.commands)
	}
}

func TestACloudComputerInUseStaysAwake(t *testing.T) {
	cloud, recording, clock, slept := newCloudComputer(t)
	clock.now = clock.now.Add(9 * time.Minute)

	if cloud.stopIfIdle(t.Context()) || *slept != 0 || len(recording.commands) != 0 {
		t.Fatal("the computer fell asleep")
	}
}

func TestASaveIsRefusedWhenTheComputerDoesNotHoldTheLastSave(t *testing.T) {
	needsPOSIXShell(t)
	marker := filepath.Join(t.TempDir(), "marker")
	refused := func(lastSave string) bool {
		command := exec.Command("bash", "-c", guardedSaveScript, "miko-save", t.TempDir(), marker, lastSave)
		command.Env = []string{"PATH=/usr/bin:/bin"}
		return exitCodeOf(command.Run()) == missingSaveExitCode
	}

	empty := refused("3")
	os.WriteFile(marker, []byte("2\n"), 0o600)
	older := refused("3")
	os.WriteFile(marker, []byte("3\n"), 0o600)
	same := refused("3")

	if !empty || !older || same {
		t.Fatalf("got %v, %v, %v", empty, older, same)
	}
}
