//go:build unix

package terminal

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type events struct {
	mutex   sync.Mutex
	removed []string
}

func (recorded *events) listen(info Info, removed bool) {
	recorded.mutex.Lock()
	defer recorded.mutex.Unlock()
	if removed {
		recorded.removed = append(recorded.removed, info.ID)
	}
}

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	recorded := &events{}
	manager := NewManager(recorded.listen)
	manager.shell = []string{"/bin/sh"}
	t.Cleanup(manager.CloseAll)
	return manager
}

func readUntil(t *testing.T, output <-chan []byte, seen *bytes.Buffer, want string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for !strings.Contains(seen.String(), want) {
		select {
		case chunk, open := <-output:
			if !open {
				t.Fatalf("output closed before %q; got %q", want, seen.String())
			}
			seen.Write(chunk)
		case <-deadline:
			t.Fatalf("timed out waiting for %q; got %q", want, seen.String())
		}
	}
}

func TestAShellRunsInTheSessionFolder(t *testing.T) {
	manager := newTestManager(t)
	folder := t.TempDir()
	info, err := manager.Open("session", folder, 80, 24)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	terminal, _ := manager.Get(info.ID)
	_, output, detach := terminal.Attach()
	defer detach()

	terminal.Write([]byte("pwd; echo done-$((40+2))\n"))

	var seen bytes.Buffer
	readUntil(t, output, &seen, "done-42")
	if !strings.Contains(seen.String(), folder) {
		t.Fatalf("expected the session folder in %q", seen.String())
	}
}

func TestReattachingReplaysEarlierOutput(t *testing.T) {
	manager := newTestManager(t)
	info, _ := manager.Open("session", t.TempDir(), 80, 24)
	terminal, _ := manager.Get(info.ID)
	_, output, detach := terminal.Attach()
	terminal.Write([]byte("echo first-$((1+1))\n"))
	var seen bytes.Buffer
	readUntil(t, output, &seen, "first-2")
	detach()

	scrollback, _, detachAgain := terminal.Attach()
	defer detachAgain()

	if !strings.Contains(string(scrollback), "first-2") {
		t.Fatalf("expected the scrollback to hold earlier output, got %q", scrollback)
	}
}

func TestExitingTheShellReportsTheExitCode(t *testing.T) {
	manager := newTestManager(t)
	info, _ := manager.Open("session", t.TempDir(), 80, 24)
	terminal, _ := manager.Get(info.ID)

	terminal.Write([]byte("exit 3\n"))

	select {
	case <-terminal.Exited():
	case <-time.After(5 * time.Second):
		t.Fatal("shell did not exit")
	}
	if finished := terminal.Info(); finished.Running || finished.ExitCode != 3 {
		t.Fatalf("unexpected info after exit %+v", finished)
	}
}

func TestClosingKillsChildProcesses(t *testing.T) {
	manager := newTestManager(t)
	info, _ := manager.Open("session", t.TempDir(), 80, 24)
	terminal, _ := manager.Get(info.ID)
	_, output, detach := terminal.Attach()
	terminal.Write([]byte("sleep 300 & echo child=$!=\n"))
	childPattern := regexp.MustCompile(`child=(\d+)=`)
	var seen bytes.Buffer
	deadline := time.After(5 * time.Second)
	for !childPattern.MatchString(seen.String()) {
		select {
		case chunk := <-output:
			seen.Write(chunk)
		case <-deadline:
			t.Fatalf("no child pid in %q", seen.String())
		}
	}
	detach()
	childPID, _ := strconv.Atoi(childPattern.FindStringSubmatch(seen.String())[1])

	if err := manager.Close(info.ID); err != nil {
		t.Fatalf("close: %v", err)
	}

	killDeadline := time.Now().Add(3 * time.Second)
	for syscall.Kill(childPID, 0) == nil {
		if time.Now().After(killDeadline) {
			t.Fatalf("child %d is still running", childPID)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := manager.Get(info.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
