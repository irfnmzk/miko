package fleet

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

func newPCFixture(t *testing.T) (fixture, string) {
	t.Helper()
	test := newFixture(t, "docker")
	pcRoot := filepath.Join(t.TempDir(), "bots")
	test.service.options.ThisPC = true
	test.service.options.PCRoot = pcRoot
	if err := test.service.Open(context.Background()); err != nil {
		t.Fatalf("open: %v", err)
	}
	return test, pcRoot
}

func findComputer(t *testing.T, service *Service, computerID string) (api.Computer, bool) {
	t.Helper()
	computers, err := service.Computers(context.Background())
	if err != nil {
		t.Fatalf("list computers: %v", err)
	}
	for _, each := range computers {
		if each.ID == computerID {
			return each, true
		}
	}
	return api.Computer{}, false
}

func TestTheDesktopListsThisPCAsAnOnlineComputer(t *testing.T) {
	test, _ := newPCFixture(t)
	pc, found := findComputer(t, test.service, store.ThisPCID)
	if !found || !pc.PC || pc.Status != api.ComputerOnline || pc.Name != "This PC" {
		t.Fatalf("this pc = %+v, found %v", pc, found)
	}
}

func TestAServerHidesThisPC(t *testing.T) {
	test, _ := newPCFixture(t)
	test.service.options.ThisPC = false
	if _, found := findComputer(t, test.service, store.ThisPCID); found {
		t.Fatal("a server listed this pc")
	}
}

func TestABotOnThisPCWorksInItsFolderUnderTheBotsFolder(t *testing.T) {
	test, pcRoot := newPCFixture(t)
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", store.ThisPCID, func(string) {}); err != nil {
		t.Fatalf("join this pc: %v", err)
	}
	home, onPC := test.service.PCHome(context.Background(), "bot1")
	if !onPC || home != filepath.Join(pcRoot, "bot1", "home") {
		t.Fatalf("home = %q, on pc %v", home, onPC)
	}
}

func TestABotCannotMoveStraightBetweenAPCAndAContainer(t *testing.T) {
	test, _ := newPCFixture(t)
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", store.ThisPCID, func(string) {}); err != nil {
		t.Fatalf("join this pc: %v", err)
	}
	err := test.service.MoveAndWait(context.Background(), "bot1", store.BuiltInComputerID, func(string) {})
	if !errors.Is(err, errMoveAcrossPC) {
		t.Fatalf("err = %v, want the move refused", err)
	}
}

func TestThisPCCannotBeDeletedOrResized(t *testing.T) {
	test, _ := newPCFixture(t)
	if err := test.service.DeleteComputer(context.Background(), store.ThisPCID); err == nil {
		t.Fatal("this pc was deleted")
	}
	if _, err := test.service.Resize(context.Background(), store.ThisPCID, 2, 4096); !errors.Is(err, errPCHasNoLimits) {
		t.Fatalf("resize err = %v", err)
	}
}

func TestARegisteredPCJoinsAndRunsABotsCommandsInItsOwnFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test pc runs Linux commands")
	}
	pcHome := t.TempDir()
	t.Setenv("HOME", pcHome)
	test := newFixture(t, "docker")
	test.service.options.PublicURL = "https://miko.example.com"
	endpoint := httptest.NewServer(agentEndpoints(test.service))
	t.Cleanup(endpoint.Close)
	join, err := test.service.RegisterPC(context.Background(), "Work laptop")
	if err != nil || !join.Computer.PC || join.Computer.Status != api.ComputerWaiting {
		t.Fatalf("register: %+v, %v", join, err)
	}
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	go agent.Start(ctx, agent.Settings{Server: endpoint.URL, JoinToken: join.JoinToken, StateFolder: t.TempDir(), Image: "pc-linux"})
	waitUntil(t, "the pc is connected", func() bool { return test.service.isConnected(join.Computer.ID) })
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", join.Computer.ID, func(string) {}); err != nil {
		t.Fatalf("join the pc: %v", err)
	}

	home, onPC := test.service.PCHome(context.Background(), "bot1")
	run, err := test.service.ForBot("bot1").Start(context.Background(), harness.MachineCommand{Line: "pwd", Directory: home})

	want := filepath.Join(pcHome, "miko", "miko.example.com", "bots", "bot1", "home")
	if !onPC || home != want || err != nil {
		t.Fatalf("home = %q (on pc %v), start err %v; want %q", home, onPC, err, want)
	}
	if output := strings.TrimSpace(string(waitForOutput(t, run))); output != want {
		t.Fatalf("pwd = %q, want %q", output, want)
	}
}

func waitForOutput(t *testing.T, run harness.MachineProcess) []byte {
	t.Helper()
	select {
	case <-run.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the command didn't finish")
	}
	return run.Output()
}

func TestAPCJoinsWithoutContainerLimits(t *testing.T) {
	test := newFixture(t, "docker")
	join, _ := test.service.RegisterPC(context.Background(), "Desk")
	joined, err := test.service.Join(context.Background(), api.JoinComputerRequest{Token: join.JoinToken, HostKey: testHostKey, Protocol: agent.Protocol, Image: "pc-windows"})
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if _, err := test.service.ComputerOfToken(context.Background(), joined.Token, AgentReport{Protocol: agent.Protocol, Image: "pc-windows"}); err != nil {
		t.Fatalf("a pc without limits was refused: %v", err)
	}
	description, _ := test.service.Describe(context.Background(), join.Computer.ID)
	if !strings.Contains(description, "Windows") || !strings.Contains(description, "PowerShell") {
		t.Fatalf("description = %q", description)
	}
}

func TestAPCGoesOfflineWhenItsAppStops(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test pc runs Linux commands")
	}
	t.Setenv("HOME", t.TempDir())
	test := newFixture(t, "docker")
	endpoint := httptest.NewServer(agentEndpoints(test.service))
	t.Cleanup(endpoint.Close)
	join, _ := test.service.RegisterPC(context.Background(), "Desk")
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	go agent.Start(ctx, agent.Settings{Server: endpoint.URL, JoinToken: join.JoinToken, StateFolder: t.TempDir(), Image: "pc-linux"})
	waitUntil(t, "the pc is connected", func() bool { return test.service.isConnected(join.Computer.ID) })

	stop()

	waitUntil(t, "the pc is offline", func() bool { return !test.service.isConnected(join.Computer.ID) })
}

func TestARegisteredPCCanBeDeleted(t *testing.T) {
	test := newFixture(t, "docker")
	join, _ := test.service.RegisterPC(context.Background(), "Old laptop")
	if err := test.service.DeleteComputer(context.Background(), join.Computer.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, found := findComputer(t, test.service, join.Computer.ID); found {
		t.Fatal("the deleted pc is still listed")
	}
}

func TestABotOnAPCIsToldWhereTheUsersOwnHomeIs(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	test, _ := newPCFixture(t)

	description, err := test.service.Describe(context.Background(), store.ThisPCID)

	if err != nil || !strings.Contains(description, "The user's own home folder is "+userHome) {
		t.Fatalf("description = %q, %v", description, err)
	}
}
