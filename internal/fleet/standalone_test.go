package fleet

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/api"
)

func agentEndpoints(service *Service) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("POST "+agent.JoinPath, func(writer http.ResponseWriter, request *http.Request) {
		var body api.JoinComputerRequest
		json.NewDecoder(request.Body).Decode(&body)
		joined, err := service.Join(request.Context(), body)
		if err != nil {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(writer).Encode(joined)
	})
	routes.HandleFunc("GET "+agent.ConnectPath, func(writer http.ResponseWriter, request *http.Request) {
		token, _ := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
		protocol, _ := strconv.Atoi(request.Header.Get(agent.ProtocolHeader))
		report := AgentReport{Protocol: protocol, Image: request.Header.Get(agent.ImageHeader), HostKey: request.Header.Get(agent.HostKeyHeader), CPUs: 2, MemoryMB: 4096}
		computerID, err := service.ComputerOfToken(request.Context(), token, report)
		if errors.Is(err, ErrOldAgent) {
			writer.WriteHeader(http.StatusUpgradeRequired)
			return
		}
		if errors.Is(err, ErrNoLimits) {
			writer.WriteHeader(http.StatusPreconditionFailed)
			return
		}
		if err != nil {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		socket, err := websocket.Accept(writer, request, nil)
		if err != nil {
			return
		}
		service.ServeComputer(request.Context(), computerID, websocket.NetConn(request.Context(), socket, websocket.MessageBinary))
	})
	return routes
}

type runningAgent struct {
	stop     context.CancelFunc
	finished chan error
}

func startAgent(t *testing.T, server string, joinToken string, state string) runningAgent {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() {
		finished <- agent.Start(ctx, agent.Settings{Server: server, JoinToken: joinToken, StateFolder: state, Image: "test"})
	}()
	t.Cleanup(cancel)
	return runningAgent{stop: cancel, finished: finished}
}

func waitUntil(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting until %s", what)
}

func newStandalone(t *testing.T) (fixture, *httptest.Server, api.StandaloneJoin) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the agent runs Linux commands")
	}
	test := newFixture(t, "docker")
	endpoint := httptest.NewServer(agentEndpoints(test.service))
	t.Cleanup(endpoint.Close)
	join, err := test.service.CreateStandalone(context.Background(), "sandbox", "https://miko.example.ts.net")
	if err != nil {
		t.Fatalf("create standalone: %v", err)
	}
	return test, endpoint, join
}

func TestAStandaloneComputerJoinsAndRunsCommandsInsideItself(t *testing.T) {
	test, endpoint, join := newStandalone(t)
	if join.Computer.Status != api.ComputerWaiting {
		t.Fatalf("expected the computer waiting to join, got %+v", join.Computer)
	}
	note := filepath.Join(t.TempDir(), "note.txt")
	os.WriteFile(note, []byte("hello from inside"), 0o600)

	stale, err := test.service.computer(context.Background(), join.Computer.ID)
	if err != nil {
		t.Fatalf("open stale computer: %v", err)
	}
	startAgent(t, endpoint.URL, join.JoinToken, t.TempDir())
	waitUntil(t, "the computer is connected", func() bool { return test.service.isConnected(join.Computer.ID) })
	opened, err := test.service.computer(context.Background(), join.Computer.ID)
	if err != nil {
		t.Fatalf("open computer: %v", err)
	}
	if opened == stale {
		t.Fatal("expected the connected computer to replace its stale cache")
	}
	content, err := opened.ReadFile(context.Background(), note)

	if err != nil || string(content) != "hello from inside" {
		t.Fatalf("expected the file read through the agent, got %q, %v", content, err)
	}
	computers, _ := test.service.Computers(context.Background())
	if computers[len(computers)-1].Status != api.ComputerOnline {
		t.Fatalf("expected the computer online, got %+v", computers)
	}
}

func TestAComputerThatMadeANewHostKeyStillConnects(t *testing.T) {
	test, endpoint, join := newStandalone(t)
	state := t.TempDir()
	first := startAgent(t, endpoint.URL, join.JoinToken, state)
	waitUntil(t, "the computer is connected", func() bool { return test.service.isConnected(join.Computer.ID) })
	joined, _ := test.service.options.Store.Computer(context.Background(), join.Computer.ID)
	first.stop()
	<-first.finished
	os.Remove(filepath.Join(state, "host.key"))

	startAgent(t, endpoint.URL, "", state)

	waitUntil(t, "the new host key is saved", func() bool {
		saved, _ := test.service.options.Store.Computer(context.Background(), join.Computer.ID)
		return saved.HostKey != joined.HostKey
	})
	waitUntil(t, "a command runs through the new tunnel", func() bool {
		opened, err := test.service.computer(context.Background(), join.Computer.ID)
		return err == nil && opened.Ensure(context.Background()) == nil
	})
}

func TestAJoinTokenWorksOnlyOnce(t *testing.T) {
	test, _, join := newStandalone(t)
	request := api.JoinComputerRequest{Token: join.JoinToken, HostKey: testHostKey, Protocol: agent.Protocol}

	_, first := test.service.Join(context.Background(), request)
	_, second := test.service.Join(context.Background(), request)

	if first != nil || !errors.Is(second, ErrUnknownComputer) {
		t.Fatalf("expected the token to work once, got %v and %v", first, second)
	}
}

func TestAnExpiredJoinTokenIsRefused(t *testing.T) {
	test, _, join := newStandalone(t)
	test.service.options.Now = func() time.Time { return time.Now().Add(2 * time.Hour) }

	_, err := test.service.Join(context.Background(), api.JoinComputerRequest{Token: join.JoinToken, HostKey: testHostKey, Protocol: agent.Protocol})

	if !errors.Is(err, ErrUnknownComputer) {
		t.Fatalf("expected the expired token refused, got %v", err)
	}
}

func TestAnAgentSpeakingAnotherProtocolIsRefused(t *testing.T) {
	test, _, join := newStandalone(t)

	_, err := test.service.Join(context.Background(), api.JoinComputerRequest{Token: join.JoinToken, HostKey: testHostKey, Protocol: agent.Protocol + 1})

	if !errors.Is(err, ErrOldAgent) {
		t.Fatalf("expected the agent refused, got %v", err)
	}
}

func TestDeletingAStandaloneComputerStopsItsAgent(t *testing.T) {
	test, endpoint, join := newStandalone(t)
	running := startAgent(t, endpoint.URL, join.JoinToken, t.TempDir())
	waitUntil(t, "the computer is connected", func() bool { return test.service.isConnected(join.Computer.ID) })

	if err := test.service.DeleteComputer(context.Background(), join.Computer.ID, DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	select {
	case err := <-running.finished:
		if err == nil || !strings.Contains(err.Error(), "removed from miko") {
			t.Fatalf("expected the agent told it was removed, got %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the agent kept running")
	}
}

func TestAStandaloneComputerNeedsMikosPublicHTTPSAddress(t *testing.T) {
	test := newFixture(t, "docker")
	for _, origin := range []string{
		"http://miko.example.ts.net",
		"https://localhost:5173",
		"https://127.0.0.1:7420",
		"https://192.168.1.20",
		"https://laptop.local",
	} {
		_, err := test.service.CreateStandalone(context.Background(), "sandbox", origin)
		if !errors.Is(err, errNoPublicAddress) {
			t.Fatalf("%s: expected the address refused, got %v", origin, err)
		}
	}
}

func TestTheJoinCommandUsesTheConfiguredPublicAddressFirst(t *testing.T) {
	test := newFixture(t, "docker")
	test.service.options.PublicURL = "https://miko.example.ts.net/"

	join, err := test.service.CreateStandalone(context.Background(), "sandbox", "http://localhost:5173")

	if err != nil || !strings.Contains(join.Docker, "MIKO_SERVER=https://miko.example.ts.net ") || strings.Contains(join.Docker, "--network host") {
		t.Fatalf("expected the public address in the command, got %v:\n%s", err, join.Docker)
	}
	if !strings.HasPrefix(join.Podman, "podman run ") || !strings.Contains(join.Podman, "MIKO_JOIN_TOKEN="+join.JoinToken) {
		t.Fatalf("expected a podman command with the token, got:\n%s", join.Podman)
	}
	if !strings.Contains(join.Kubernetes, "value: https://miko.example.ts.net") || !strings.Contains(join.Docker, "MIKO_JOIN_TOKEN="+join.JoinToken) {
		t.Fatalf("expected the address and token in both commands, got:\n%s", join.Kubernetes)
	}
}

func TestAStandaloneComputerWithoutLimitsIsRefused(t *testing.T) {
	test, _, join := newStandalone(t)
	joined, _ := test.service.Join(context.Background(), api.JoinComputerRequest{Token: join.JoinToken, HostKey: testHostKey, Protocol: agent.Protocol})

	_, unlimited := test.service.ComputerOfToken(context.Background(), joined.Token, AgentReport{Protocol: agent.Protocol, CPUs: 0, MemoryMB: 4096})
	computers, _ := test.service.Computers(context.Background())
	_, limited := test.service.ComputerOfToken(context.Background(), joined.Token, AgentReport{Protocol: agent.Protocol, CPUs: 2, MemoryMB: 4096})

	if !errors.Is(unlimited, ErrNoLimits) || !strings.Contains(computers[len(computers)-1].Problem, "--cpus") {
		t.Fatalf("expected the unlimited computer refused with the reason shown, got %v and %+v", unlimited, computers)
	}
	if limited != nil {
		t.Fatalf("expected a limited computer accepted, got %v", limited)
	}
}

func TestUpdatingAStandaloneComputerKeepsItsHomeAndLimitsWithoutAJoinToken(t *testing.T) {
	test := newFixture(t, "docker")
	test.service.options.PublicURL = "https://miko.example.ts.net"
	join, err := test.service.CreateStandalone(context.Background(), "sandbox", "")
	if err != nil {
		t.Fatal(err)
	}
	record, _ := test.service.options.Store.Computer(context.Background(), join.Computer.ID)
	record.CPUs, record.MemoryMB = 10, 12288
	if err := test.service.options.Store.UpdateComputer(context.Background(), record); err != nil {
		t.Fatal(err)
	}

	update, err := test.service.ImageUpdate(context.Background(), record.ID, "")

	if err != nil || len(update.Docker) != 3 {
		t.Fatalf("expected three docker steps, got %v: %+v", err, update)
	}
	start := update.Docker[2].Command
	for _, wanted := range []string{"--cpus 10 --memory 12g", "--volume " + ContainerName(record.ID) + "-home:/home/miko", "MIKO_SERVER=https://miko.example.ts.net", update.Image} {
		if !strings.Contains(start, wanted) {
			t.Fatalf("expected %q in the start command:\n%s", wanted, start)
		}
	}
	if strings.Contains(start, "MIKO_JOIN_TOKEN") {
		t.Fatalf("expected no join token, the computer keeps its link:\n%s", start)
	}
	if update.Docker[1].Command != "docker rm --force "+ContainerName("sandbox") || !strings.HasPrefix(update.Podman[0].Command, "podman pull ") {
		t.Fatalf("expected the old container removed and podman steps, got %+v", update)
	}
	if update.Kubernetes[0].Command != "kubectl set image statefulset/"+ContainerName("sandbox")+" computer="+update.Image {
		t.Fatalf("expected kubectl set image, got %q", update.Kubernetes[0].Command)
	}
}

func TestOnlyAStandaloneComputerIsUpdatedByHand(t *testing.T) {
	test := newFixture(t, "docker")
	test.service.options.PublicURL = "https://miko.example.ts.net"

	_, err := test.service.ImageUpdate(context.Background(), "built-in", "")

	if err == nil || !strings.Contains(err.Error(), "Only a standalone computer") {
		t.Fatalf("expected a computer on a machine to be refused, got %v", err)
	}
}
