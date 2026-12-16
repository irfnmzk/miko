package desktop

import (
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/workspace"
)

type recorder struct {
	mutex     sync.Mutex
	addresses []string
	states    []deviceState
}

func (seen *recorder) navigate(address string) {
	seen.mutex.Lock()
	defer seen.mutex.Unlock()
	seen.addresses = append(seen.addresses, address)
}

func (seen *recorder) announce(state deviceState) {
	seen.mutex.Lock()
	defer seen.mutex.Unlock()
	seen.states = append(seen.states, state)
}

func (seen *recorder) lastState() deviceState {
	seen.mutex.Lock()
	defer seen.mutex.Unlock()
	if len(seen.states) == 0 {
		return deviceState{}
	}
	return seen.states[len(seen.states)-1]
}

func newTestShell(t *testing.T) (*shell, *recorder) {
	t.Helper()
	return newTestShellWith(t, "miko-test-missing-docker")
}

func newTestShellWith(t *testing.T, containerCommand string) (*shell, *recorder) {
	t.Helper()
	home := t.TempDir()
	opened := newShell(workspace.Settings{
		Home:             home,
		Listen:           func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") },
		KiroCommand:      "miko-test-missing-kiro",
		ContainerCommand: containerCommand,
	})
	seen := &recorder{}
	opened.navigate = seen.navigate
	opened.announce = seen.announce
	t.Cleanup(opened.shutdown)
	return opened, seen
}

func TestAFreshAppOpensTheStartPage(t *testing.T) {
	opened, _ := newTestShell(t)

	address, err := opened.begin()

	if err != nil || !strings.HasPrefix(address, "http://127.0.0.1:") {
		t.Fatalf("expected the start page, got %q, %v", address, err)
	}
	if !opened.trusts(address + "anything") {
		t.Fatal("expected the start page to control the window")
	}
}

func TestRunningHereStartsTheWorkspaceAndSignsTheWindowIn(t *testing.T) {
	opened, seen := newTestShell(t)
	opened.begin()

	if err := opened.runHere(); err != nil {
		t.Fatalf("run here: %v", err)
	}
	saved, _ := opened.file.read()
	if saved.Mode != modeLocal || opened.workspace() == nil {
		t.Fatalf("expected a local workspace, got %+v", saved)
	}
	if len(seen.addresses) == 0 || !strings.Contains(seen.addresses[0], "/pair#code=") {
		t.Fatalf("expected the window to open a pairing link, got %q", seen.addresses)
	}
}

func TestConnectingRemembersTheServerAndTrustsItsPages(t *testing.T) {
	opened, _ := newTestShell(t)
	opened.begin()

	if err := opened.connect("https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv"); err != nil {
		t.Fatalf("connect: %v", err)
	}

	saved, _ := opened.file.read()
	if saved.Mode != modeServer || saved.Server != "https://miko.example.ts.net" {
		t.Fatalf("expected the server to be saved, got %+v", saved)
	}
	if !opened.trusts("https://miko.example.ts.net/bots/1") || opened.trusts("https://other.example/") {
		t.Fatal("expected only the server's pages to control the window")
	}
}

func TestThePageHearsWhichServerTheAppUses(t *testing.T) {
	opened, seen := newTestShell(t)
	opened.begin()
	opened.connect("https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv")

	opened.announceState()

	if state := seen.lastState(); state.Mode != modeServer || state.Server != "https://miko.example.ts.net" {
		t.Fatalf("expected the page to hear the server, got %+v", state)
	}
}

func TestLeavingTheServerGoesBackToTheStartPage(t *testing.T) {
	opened, seen := newTestShell(t)
	opened.begin()
	opened.connect("https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv")
	opened.closeChooser()

	opened.leaveServer()

	saved, _ := opened.file.read()
	if saved.Mode != "" || saved.Server != "" {
		t.Fatalf("expected the server to be forgotten, got %+v", saved)
	}
	last := seen.addresses[len(seen.addresses)-1]
	if !strings.HasPrefix(last, "http://127.0.0.1:") {
		t.Fatalf("expected the start page, got %q", last)
	}
}

func TestTheDeviceStateScriptCarriesTheState(t *testing.T) {
	script := deviceStateScript(deviceState{Mode: modeServer, Server: "https://miko.example.ts.net"})
	if !strings.Contains(script, `"miko:device-state"`) || !strings.Contains(script, `"server":"https://miko.example.ts.net"`) {
		t.Fatalf("unexpected script %s", script)
	}
}
