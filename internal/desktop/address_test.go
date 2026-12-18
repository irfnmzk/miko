package desktop

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func portOf(listener net.Listener) int {
	return listener.Addr().(*net.TCPAddr).Port
}

func listenOnce(t *testing.T, home string) net.Listener {
	t.Helper()
	listener, err := listenOnSavedPort(&savedFile{home: home})()
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return listener
}

func TestTheFirstLaunchPicksAFreeLoopbackPortAndSavesIt(t *testing.T) {
	home := t.TempDir()

	listener := listenOnce(t, home)
	defer listener.Close()

	saved, _ := readSettings(home)
	if saved.Port != portOf(listener) || saved.Port == 0 {
		t.Fatalf("expected port %d saved, got %d", portOf(listener), saved.Port)
	}
	if host, _, _ := net.SplitHostPort(listener.Addr().String()); host != "127.0.0.1" {
		t.Fatalf("expected loopback only, got %s", host)
	}
}

func TestALaterLaunchReusesTheSavedPort(t *testing.T) {
	home := t.TempDir()
	first := listenOnce(t, home)
	port := portOf(first)
	first.Close()

	second := listenOnce(t, home)
	defer second.Close()

	if portOf(second) != port {
		t.Fatalf("expected port %d again, got %d", port, portOf(second))
	}
}

func TestATakenSavedPortIsReplacedWithANewFreeOne(t *testing.T) {
	home := t.TempDir()
	taken := listenOnce(t, home)
	defer taken.Close()

	replacement := listenOnce(t, home)
	defer replacement.Close()

	saved, _ := readSettings(home)
	if portOf(replacement) == portOf(taken) || saved.Port != portOf(replacement) {
		t.Fatalf("expected a new port saved, got %d (taken %d, saved %d)", portOf(replacement), portOf(taken), saved.Port)
	}
}

func TestUnreadableSettingsStartOverWithAFreePort(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, settingsFile), []byte("not json"), 0o600)

	listener := listenOnce(t, home)
	defer listener.Close()

	saved, _ := readSettings(home)
	if saved.Port != portOf(listener) {
		t.Fatalf("expected the new port saved, got %d", saved.Port)
	}
}

func TestSavingThePortKeepsTheSavedServers(t *testing.T) {
	home := t.TempDir()
	file := &savedFile{home: home}
	file.update(func(saved *savedSettings) {
		saved.Mode, saved.Server, saved.Servers = modeServer, "https://a.example.com", []string{"https://a.example.com"}
	})

	listener := listenOnce(t, home)
	defer listener.Close()

	saved, _ := file.read()
	if saved.Server != "https://a.example.com" || len(saved.Servers) != 1 || saved.Port == 0 {
		t.Fatalf("saved = %+v", saved)
	}
	if _, err := os.Stat(filepath.Join(home, settingsFile+".new")); err == nil {
		t.Fatal("a half-written settings file was left behind")
	}
}
