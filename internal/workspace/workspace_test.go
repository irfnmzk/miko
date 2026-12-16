package workspace

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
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

func TestTheApiNeedsASignIn(t *testing.T) {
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
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.StatusCode)
	}
}

func TestAPairingCodeOpensTheApi(t *testing.T) {
	running, err := Start(testSettings(t.TempDir()))
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer stop(t, running)
	if running.HasSignIns(context.Background()) {
		t.Fatal("expected a new workspace to have no sign-ins")
	}
	code, err := running.NewPairingCode(context.Background())
	if err != nil {
		t.Fatalf("new pairing code: %v", err)
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base := "http://" + running.Address()

	paired, err := client.Post(base+"/api/auth/pair", "application/json", strings.NewReader(`{"code":"`+code+`","name":"Test"}`))
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	paired.Body.Close()
	response, err := client.Get(base + "/api/sessions")
	if err != nil {
		t.Fatalf("get sessions: %v", err)
	}
	response.Body.Close()

	if paired.StatusCode != http.StatusOK || response.StatusCode != http.StatusOK {
		t.Fatalf("expected pairing to open the api, got %d then %d", paired.StatusCode, response.StatusCode)
	}
	if !running.HasSignIns(context.Background()) {
		t.Fatal("expected the sign-in to be kept")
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

func TestThePublicUrlsHostIsAllowed(t *testing.T) {
	hosts := allowedHosts(Settings{AllowedHosts: []string{"box"}, PublicURL: "https://miko.example.ts.net"})
	if len(hosts) != 2 || hosts[0] != "box" || hosts[1] != "miko.example.ts.net" {
		t.Fatalf("got %v", hosts)
	}
}

func TestNoPublicUrlAllowsOnlyTheGivenHosts(t *testing.T) {
	hosts := allowedHosts(Settings{AllowedHosts: []string{"box"}})
	if len(hosts) != 1 || hosts[0] != "box" {
		t.Fatalf("got %v", hosts)
	}
}
