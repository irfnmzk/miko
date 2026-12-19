package kiro

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

type fakeToolHost struct {
	mutex  sync.Mutex
	visits map[string]int
	server *httptest.Server
}

func startFakeToolHost(t *testing.T) *fakeToolHost {
	t.Helper()
	host := &fakeToolHost{visits: map[string]int{}}
	host.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		host.mutex.Lock()
		host.visits[request.Header.Get("Authorization")]++
		host.mutex.Unlock()
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(host.server.Close)
	return host
}

func (host *fakeToolHost) toolServer(token string) harness.ToolServer {
	return harness.ToolServer{
		Name:    "miko",
		URL:     host.server.URL + "/mcp",
		Headers: []harness.Header{{Name: "Authorization", Value: "Bearer " + token}},
	}
}

func (host *fakeToolHost) visitsOf(server harness.ToolServer) int {
	host.mutex.Lock()
	defer host.mutex.Unlock()
	return host.visits[server.Headers[0].Value]
}

func startFakeKiroWithTools(t *testing.T, host *fakeToolHost) *Kiro {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	kiro := New(Options{
		Command:          os.Args[0],
		Arguments:        []string{},
		Logs:             &lockedBuffer{},
		ToolServerVisits: host.visitsOf,
		ToolsWait:        300 * time.Millisecond,
	})
	t.Cleanup(func() { kiro.Close(context.Background()) })
	return kiro
}

func TestResumingSucceedsWhenKiroReachesMikosTools(t *testing.T) {
	host := startFakeToolHost(t)
	kiro := startFakeKiroWithTools(t, host)
	setup := harness.Setup{Cwd: t.TempDir(), ToolServers: []harness.ToolServer{host.toolServer("thread-token")}}

	if err := kiro.ResumeSession(context.Background(), "old-session", setup); err != nil {
		t.Fatalf("resume: %v", err)
	}
}

func TestResumingFailsWhenKiroLeavesOutMikosTools(t *testing.T) {
	t.Setenv(skipToolsVariable, "1")
	host := startFakeToolHost(t)
	kiro := startFakeKiroWithTools(t, host)
	setup := harness.Setup{Cwd: t.TempDir(), ToolServers: []harness.ToolServer{host.toolServer("thread-token")}}

	err := kiro.ResumeSession(context.Background(), "old-session", setup)

	if !errors.Is(err, errToolsNotConnected) {
		t.Fatalf("expected the missing tools to fail the resume, got %v", err)
	}
	if kiro.isResumed("old-session") {
		t.Fatal("expected the session not to count as resumed")
	}
}

func TestToolsKiroAlreadyReachedInThisProcessAreNotAwaitedAgain(t *testing.T) {
	t.Setenv(skipToolsVariable, "1")
	host := startFakeToolHost(t)
	kiro := startFakeKiroWithTools(t, host)
	setup := harness.Setup{Cwd: t.TempDir(), ToolServers: []harness.ToolServer{host.toolServer("main-token")}}
	if _, err := kiro.NewSession(context.Background(), setup); err != nil {
		t.Fatalf("new session: %v", err)
	}

	if err := kiro.ResumeSession(context.Background(), "other-session", setup); err != nil {
		t.Fatalf("expected the known tools to be trusted, got %v", err)
	}
}

func TestARestartedKiroMustReachMikosToolsAgain(t *testing.T) {
	t.Setenv(skipToolsVariable, "1")
	host := startFakeToolHost(t)
	kiro := startFakeKiroWithTools(t, host)
	setup := harness.Setup{Cwd: t.TempDir(), ToolServers: []harness.ToolServer{host.toolServer("main-token")}}
	if _, err := kiro.NewSession(context.Background(), setup); err != nil {
		t.Fatalf("new session: %v", err)
	}
	kiro.Close(context.Background())

	err := kiro.ResumeSession(context.Background(), "fake-session", setup)

	if !errors.Is(err, errToolsNotConnected) {
		t.Fatalf("expected the restarted kiro to need the tools again, got %v", err)
	}
}
