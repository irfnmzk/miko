package fleet

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

type fixture struct {
	service *Service
	store   *store.Store
	home    string
}

func newFixture(t *testing.T, builtInCommand string) fixture {
	t.Helper()
	home := t.TempDir()
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	service := New(Options{Store: database, Home: home, HostRoot: filepath.Join(home, "bots"), BuiltInCommand: builtInCommand, BuiltInName: "miko-computer-test"})
	t.Cleanup(service.Close)
	return fixture{service: service, store: database, home: home}
}

func (test fixture) addBot(t *testing.T, botID string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	sessionID := "chat-" + botID
	if err := test.store.CreateSession(ctx, store.Session{ID: sessionID, Location: "bot", HarnessSessionID: "agent-" + botID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := test.store.CreateBot(ctx, store.Bot{ID: botID, Name: botID, SessionID: sessionID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
}

func (test fixture) addUnreachableComputer(t *testing.T) string {
	t.Helper()
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	listener.Close()
	number, _ := strconv.Atoi(port)
	now := time.Now()
	record := store.Computer{
		ID: "laptop", Name: "Laptop", Kind: string(api.ComputerSSH), Host: "127.0.0.1", Port: number, Username: "miko",
		HostKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJdD7y3aLq454yWBdwLWbieU1ebz9/cu7/QEXn9OIeZJ", Runtime: "docker", CreatedAt: now, UpdatedAt: now,
	}
	if err := test.store.CreateComputer(context.Background(), record); err != nil {
		t.Fatalf("create computer: %v", err)
	}
	return record.ID
}

func TestEveryBotStartsOnTheBuiltInComputer(t *testing.T) {
	test := newFixture(t, "docker")
	test.addBot(t, "bot1")

	computers, err := test.service.List(context.Background())

	if err != nil || len(computers) != 1 || computers[0].Kind != api.ComputerBuiltIn || strings.Join(computers[0].BotIDs, ",") != "bot1" {
		t.Fatalf("expected bot1 on the built-in computer, got %+v, %v", computers, err)
	}
}

func TestTheBuiltInComputerAndComputersWithBotsCannotBeRemoved(t *testing.T) {
	test := newFixture(t, "docker")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", laptop)

	builtInErr := test.service.Delete(context.Background(), store.BuiltInComputerID)
	inUseErr := test.service.Delete(context.Background(), laptop)
	test.store.SetBotComputer(context.Background(), "bot1", store.BuiltInComputerID)
	freeErr := test.service.Delete(context.Background(), laptop)

	if _, isProblem := problem.Message(builtInErr); !isProblem {
		t.Fatalf("expected the built-in computer kept, got %v", builtInErr)
	}
	if _, isProblem := problem.Message(inUseErr); !isProblem {
		t.Fatalf("expected a computer with bots kept, got %v", inUseErr)
	}
	if freeErr != nil {
		t.Fatalf("expected an unused computer removed, got %v", freeErr)
	}
}

func TestMikoMakesItsOwnSSHKeyOnceAndShowsHowToTrustIt(t *testing.T) {
	test := newFixture(t, "docker")

	first, firstErr := test.service.Access()
	second, _ := test.service.Access()
	info, statErr := os.Stat(filepath.Join(test.home, "ssh", "id_ed25519"))

	if firstErr != nil || statErr != nil || first.PublicKey != second.PublicKey || !strings.HasPrefix(first.PublicKey, "ssh-ed25519 ") {
		t.Fatalf("expected one stable key, got %q and %q (%v, %v)", first.PublicKey, second.PublicKey, firstErr, statErr)
	}
	if info.Mode().Perm() != 0o600 || !strings.Contains(first.Command, first.PublicKey) || !strings.Contains(first.Command, "authorized_keys") {
		t.Fatalf("unexpected key file mode %v or command %q", info.Mode().Perm(), first.Command)
	}
}

func TestANewComputerNeedsANameAUserAndACheckedFingerprint(t *testing.T) {
	test := newFixture(t, "docker")
	valid := api.CreateComputerRequest{Name: "Laptop", Host: "laptop.local", User: "miko", Runtime: "podman", HostKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJdD7y3aLq454yWBdwLWbieU1ebz9/cu7/QEXn9OIeZJ"}
	broken := []func(request *api.CreateComputerRequest){
		func(request *api.CreateComputerRequest) { request.Name = " " },
		func(request *api.CreateComputerRequest) { request.Host = "" },
		func(request *api.CreateComputerRequest) { request.User = "" },
		func(request *api.CreateComputerRequest) { request.Runtime = "lxc" },
		func(request *api.CreateComputerRequest) { request.HostKey = "" },
		func(request *api.CreateComputerRequest) { request.Port = 70000 },
	}

	for index, breakIt := range broken {
		request := valid
		breakIt(&request)
		_, err := test.service.Create(context.Background(), request)
		if _, isProblem := problem.Message(err); !isProblem {
			t.Fatalf("case %d: expected a problem, got %v", index, err)
		}
	}
}

func TestAnAgentSessionFindsItsBotsComputer(t *testing.T) {
	test := newFixture(t, "docker")
	test.addBot(t, "bot1")

	_, found := test.service.ForAgentSession(context.Background(), "agent-bot1")
	_, unknown := test.service.ForAgentSession(context.Background(), "agent-nobody")

	if found != nil || unknown == nil {
		t.Fatalf("expected only the known session to resolve, got %v and %v", found, unknown)
	}
}

func TestABotCannotMoveWhileItWorks(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.service.SetBotHooks(func(context.Context, string) bool { return true }, nil)

	err := test.service.Move(context.Background(), "bot1", laptop, false)

	if _, isProblem := problem.Message(err); !isProblem {
		t.Fatalf("expected the move refused, got %v", err)
	}
}

func waitForMove(t *testing.T, service *Service, botID string) *api.BotMove {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		state := service.MoveState(botID)
		if state == nil || state.Step == api.MoveFailed {
			return state
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the move did not finish")
	return nil
}

func TestMovingAwayFromAnUnreachableComputerOffersForce(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", laptop)

	started := test.service.Move(context.Background(), "bot1", store.BuiltInComputerID, false)
	failed := waitForMove(t, test.service, "bot1")
	stillOn, _ := test.store.BotComputer(context.Background(), "bot1")
	forced := test.service.Move(context.Background(), "bot1", store.BuiltInComputerID, true)
	finished := waitForMove(t, test.service, "bot1")
	nowOn, _ := test.store.BotComputer(context.Background(), "bot1")

	if started != nil || failed == nil || !failed.CanForce || !strings.Contains(failed.Error, "Move anyway") || stillOn != laptop {
		t.Fatalf("expected the move to fail with a force offer, got %v, %+v on %s", started, failed, stillOn)
	}
	if forced != nil || finished != nil || nowOn != store.BuiltInComputerID {
		t.Fatalf("expected the forced move done, got %v, %+v on %s", forced, finished, nowOn)
	}
}

func TestAMovingBotIsFrozenForTheUserAndWorksAsIfOffline(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.service.startMove("bot1", laptop)

	err := test.service.Reach(context.Background(), "bot1")
	second := test.service.Move(context.Background(), "bot1", laptop, false)
	message := test.service.RefuseWhileMoving(context.Background(), "chat-bot1")

	if !computer.IsOffline(err) {
		t.Fatalf("expected the moving bot's computer offline, got %v", err)
	}
	if _, isProblem := problem.Message(second); !isProblem {
		t.Fatalf("expected a second move refused, got %v", second)
	}
	if _, isProblem := problem.Message(message); !isProblem {
		t.Fatalf("expected the user's message refused while moving, got %v", message)
	}
}

func TestAFailedMoveCanBeDismissed(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", laptop)
	var changes atomic.Int32
	test.service.SetBotHooks(nil, func(context.Context, string) { changes.Add(1) })

	test.service.Move(context.Background(), "bot1", store.BuiltInComputerID, false)
	waitForMove(t, test.service, "bot1")
	test.service.DismissMove(context.Background(), "bot1")

	if state := test.service.MoveState("bot1"); state != nil || changes.Load() < 3 {
		t.Fatalf("expected the failure cleared and published, got %+v after %d changes", state, changes.Load())
	}
}
