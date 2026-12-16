package desktop

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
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

func workingRuntime(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake runtime is a shell script")
	}
	script := filepath.Join(t.TempDir(), "docker")
	os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755)
	return script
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

func deviceLinkPayload(computerID string) string {
	content, _ := json.Marshal(deviceRequest{ComputerID: computerID, Token: "token", ServerKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJdD7y3aLq454yWBdwLWbieU1ebz9/cu7/QEXn9OIeZJ"})
	return base64.RawURLEncoding.EncodeToString(content)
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

func TestThisDeviceCanBeTurnedOnAndOffForTheServer(t *testing.T) {
	opened, seen := newTestShellWith(t, workingRuntime(t))
	opened.begin()
	opened.connect("https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv")

	if err := opened.deviceOn(deviceLinkPayload("laptop")); err != nil {
		t.Fatalf("device on: %v", err)
	}
	if state := seen.lastState(); state.ComputerID != "laptop" || state.Mode != modeServer || state.HostKey == "" {
		t.Fatalf("expected the page to hear about the device, got %+v", state)
	}

	opened.deviceOff()

	saved, _ := opened.file.read()
	if saved.Device != nil || seen.lastState().ComputerID != "" {
		t.Fatalf("expected the device to be forgotten, got %+v", saved.Device)
	}
}

func TestADeviceWithoutItsContainerRuntimeCannotBeTurnedOn(t *testing.T) {
	opened, seen := newTestShell(t)
	opened.begin()
	opened.connect("https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv")

	err := opened.deviceOn(deviceLinkPayload("laptop"))

	if err == nil || !strings.Contains(err.Error(), "isn't installed on this machine") {
		t.Fatalf("expected the missing runtime to be named, got %v", err)
	}
	saved, _ := opened.file.read()
	state := seen.lastState()
	if saved.Device != nil || !state.Checked || state.Problem == "" {
		t.Fatalf("expected no device and the problem told to the page, got %+v and %+v", saved.Device, state)
	}
}

func TestThePageHearsWhetherTheRuntimeWorks(t *testing.T) {
	opened, seen := newTestShellWith(t, workingRuntime(t))
	opened.begin()

	opened.recheckRuntime()

	if state := seen.lastState(); !state.Checked || state.Problem != "" {
		t.Fatalf("expected a working runtime, got %+v", state)
	}
}

func TestADeviceCannotBeTurnedOnWhileMikoRunsHere(t *testing.T) {
	opened, _ := newTestShell(t)
	opened.begin()
	opened.runHere()

	if err := opened.deviceOn(deviceLinkPayload("laptop")); err == nil {
		t.Fatal("expected the local app to refuse")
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
	script := deviceStateScript(deviceState{Mode: modeServer, ComputerID: "laptop"})
	if !strings.Contains(script, `"miko:device-state"`) || !strings.Contains(script, `"computerId":"laptop"`) {
		t.Fatalf("unexpected script %s", script)
	}
}
