package workspace

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/instance"
)

func testSettings(home string) Settings {
	return Settings{
		Home:             home,
		Listen:           func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") },
		KiroCommand:      "miko-test-missing-kiro",
		ContainerCommand: "miko-test-missing-docker",
	}
}

func stop(t *testing.T, running *Workspace) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := running.Stop(ctx); err != nil {
		t.Fatalf("stop: %v", err)
	}
}

func TestAStartedWorkspaceAnswersOnTheAddressItListensOn(t *testing.T) {
	running, err := Start(testSettings(t.TempDir()))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop(t, running)

	response, err := http.Get("http://" + running.Address() + "/api/sessions")

	if err != nil {
		t.Fatalf("get sessions: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
}

func TestASecondWorkspaceOnTheSameHomeIsRefused(t *testing.T) {
	home := t.TempDir()
	running, err := Start(testSettings(home))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop(t, running)

	_, err = Start(testSettings(home))

	if !errors.Is(err, instance.ErrInUse) {
		t.Fatalf("expected ErrInUse, got %v", err)
	}
}

func TestAStoppedWorkspaceFreesItsHomeAndPort(t *testing.T) {
	home := t.TempDir()
	first, err := Start(testSettings(home))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	address := first.Address()
	stop(t, first)

	settings := testSettings(home)
	settings.Listen = func() (net.Listener, error) { return net.Listen("tcp", address) }
	second, err := Start(settings)

	if err != nil {
		t.Fatalf("expected the home and port free again, got %v", err)
	}
	stop(t, second)
}

func TestAFailedListenReleasesTheHome(t *testing.T) {
	home := t.TempDir()
	settings := testSettings(home)
	settings.Listen = func() (net.Listener, error) { return nil, errors.New("port taken") }

	_, failed := Start(settings)
	running, err := Start(testSettings(home))

	if failed == nil || err != nil {
		t.Fatalf("expected the first start to fail and the second to work, got %v and %v", failed, err)
	}
	stop(t, running)
}
