package desktop

import (
	"context"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/agent"
)

type startedAgents struct {
	mutex    sync.Mutex
	settings []agent.Settings
}

func (started *startedAgents) start(ctx context.Context, settings agent.Settings) error {
	started.mutex.Lock()
	started.settings = append(started.settings, settings)
	started.mutex.Unlock()
	<-ctx.Done()
	return ctx.Err()
}

func (started *startedAgents) waitFor(t *testing.T, count int) []agent.Settings {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		started.mutex.Lock()
		got := append([]agent.Settings{}, started.settings...)
		started.mutex.Unlock()
		if len(got) >= count {
			return got
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("expected %d agents to start", count)
	return nil
}

func TestRegisteringThisPCStartsAnAgentForThatServer(t *testing.T) {
	started := &startedAgents{}
	agents := newPCAgents(t.TempDir(), started.start)
	t.Cleanup(agents.stopAll)

	agents.register("https://miko.example.com", "join-token")

	settings := started.waitFor(t, 1)[0]
	if settings.Server != "https://miko.example.com" || settings.JoinToken != "join-token" || settings.Image != "pc-"+runtime.GOOS {
		t.Fatalf("settings = %+v", settings)
	}
}

func TestThisPCServesEveryServerItJoinedWhenTheAppStarts(t *testing.T) {
	home := t.TempDir()
	first := newPCAgents(home, (&startedAgents{}).start)
	state := agent.State{Folder: first.stateFolder("https://a.example.com")}
	state.Prepare()
	state.SaveLink(agent.Link{Server: "https://a.example.com", ComputerID: "pc1", Token: "t"})
	started := &startedAgents{}
	agents := newPCAgents(home, started.start)
	t.Cleanup(agents.stopAll)

	agents.resumeAll()

	settings := started.waitFor(t, 1)[0]
	if settings.Server != "https://a.example.com" || settings.JoinToken != "" {
		t.Fatalf("settings = %+v", settings)
	}
}

func TestTheWindowCanAskToRegisterThisPC(t *testing.T) {
	request, known := parseWindowMessage("miko:window:key:register-pc:abc123", "key")
	if !known || request.action != actionRegisterPC || request.target != "abc123" {
		t.Fatalf("request = %+v, known %v", request, known)
	}
}

func TestTheWindowRegistersThisPCWithTheServerItIsOn(t *testing.T) {
	opened, _ := newTestShell(t)
	started := &startedAgents{}
	opened.pcs = newPCAgents(t.TempDir(), started.start)
	t.Cleanup(opened.pcs.stopAll)
	opened.file.update(func(saved *savedSettings) { saved.Mode, saved.Server = modeServer, "https://miko.example.com" })

	opened.registerPC("join-token")

	settings := started.waitFor(t, 1)[0]
	if settings.Server != "https://miko.example.com" || settings.JoinToken != "join-token" {
		t.Fatalf("settings = %+v", settings)
	}
}

func TestThisPCKnowsWhichServersItServesUntilAnAgentStops(t *testing.T) {
	stopped := make(chan struct{})
	agents := newPCAgents(t.TempDir(), func(ctx context.Context, settings agent.Settings) error {
		<-stopped
		return nil
	})
	t.Cleanup(agents.stopAll)

	agents.register("https://miko.example.com", "join-token")
	serving := agents.servers()
	close(stopped)

	if len(serving) != 1 || serving[0] != "https://miko.example.com" {
		t.Fatalf("serving = %v", serving)
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(agents.servers()) > 0 {
		if time.Now().After(deadline) {
			t.Fatal("a stopped agent still counted as serving")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTheWindowCanOpenOnlyWebLinksInTheBrowser(t *testing.T) {
	request, known := parseWindowMessage("miko:window:key:open-url:https://github.com/login/device?x=1", "key")
	if !known || request.action != actionOpenURL || request.target != "https://github.com/login/device?x=1" {
		t.Fatalf("request = %+v, known %v", request, known)
	}
	for _, refused := range []string{"file:///etc/passwd", "javascript:alert(1)", "notaurl"} {
		if _, known := parseWindowMessage("miko:window:key:open-url:"+refused, "key"); known {
			t.Errorf("%q was accepted", refused)
		}
	}
}
