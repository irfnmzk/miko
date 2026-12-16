package fleet

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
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

const testHostKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJdD7y3aLq454yWBdwLWbieU1ebz9/cu7/QEXn9OIeZJ"

type fixture struct {
	service *Service
	store   *store.Store
	home    string
}

func newFixture(t *testing.T, localCommand string) fixture {
	t.Helper()
	home := t.TempDir()
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	service := New(Options{Store: database, Home: home, HostRoot: filepath.Join(home, "bots"), LocalCommand: localCommand, BuiltInName: "miko-computer-test", Image: "miko-computer:test"})
	t.Cleanup(service.Close)
	return fixture{service: service, store: database, home: home}
}

func loggingRuntime(t *testing.T) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake runtime is a shell script")
	}
	folder := t.TempDir()
	log := filepath.Join(folder, "calls")
	script := filepath.Join(folder, "fake-docker")
	os.WriteFile(script, []byte("#!/bin/sh\necho \"$*\" >> "+log+"\n"), 0o755)
	return script, log
}

func calls(t *testing.T, log string) string {
	t.Helper()
	content, _ := os.ReadFile(log)
	return string(content)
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

func (test fixture) sizeLocal(t *testing.T, cpus float64, memoryMB int) {
	t.Helper()
	if err := test.store.SaveMachineCapacity(context.Background(), store.LocalMachineID, cpus, memoryMB); err != nil {
		t.Fatalf("size this machine: %v", err)
	}
}

func (test fixture) addUnreachableComputer(t *testing.T) string {
	t.Helper()
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	listener.Close()
	number, _ := strconv.Atoi(port)
	now := time.Now()
	ctx := context.Background()
	machine := store.Machine{ID: "m-laptop", Name: "Laptop", Kind: string(api.MachineSSH), Host: "127.0.0.1", Port: number, Username: "miko", HostKey: testHostKey, Runtime: "docker", CPUs: 8, MemoryMB: 16384, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateMachine(ctx, machine); err != nil {
		t.Fatalf("create machine: %v", err)
	}
	record := store.Computer{ID: "laptop", Name: "laptop", MachineID: machine.ID, CPUs: 2, MemoryMB: 4096, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateComputer(ctx, record); err != nil {
		t.Fatalf("create computer: %v", err)
	}
	return record.ID
}

func TestANewBotHasNoComputer(t *testing.T) {
	test := newFixture(t, "docker")
	test.addBot(t, "bot1")

	err := test.service.Reach(context.Background(), "bot1")
	computers, listErr := test.service.Computers(context.Background())

	if !errors.Is(err, computer.ErrNoComputer) || !computer.IsOffline(err) {
		t.Fatalf("expected no computer, got %v", err)
	}
	if listErr != nil || len(computers) != 1 || computers[0].ID != store.BuiltInComputerID || len(computers[0].BotIDs) != 0 {
		t.Fatalf("expected only the built-in computer, empty, got %+v, %v", computers, listErr)
	}
}

func TestThisMachineAndMachinesWithComputersCannotBeRemoved(t *testing.T) {
	test := newFixture(t, "docker")
	test.addUnreachableComputer(t)

	localErr := test.service.DeleteMachine(context.Background(), store.LocalMachineID)
	usedErr := test.service.DeleteMachine(context.Background(), "m-laptop")
	test.store.DeleteComputer(context.Background(), "laptop")
	freeErr := test.service.DeleteMachine(context.Background(), "m-laptop")

	if _, isProblem := problem.Message(localErr); !isProblem {
		t.Fatalf("expected this machine kept, got %v", localErr)
	}
	if _, isProblem := problem.Message(usedErr); !isProblem {
		t.Fatalf("expected a machine with computers kept, got %v", usedErr)
	}
	if freeErr != nil {
		t.Fatalf("expected an empty machine removed, got %v", freeErr)
	}
}

func TestAComputerWithBotsCannotBeDeleted(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", store.BuiltInComputerID)

	inUse := test.service.DeleteComputer(context.Background(), store.BuiltInComputerID)
	test.store.SetBotComputer(context.Background(), "bot1", laptop)
	free := test.service.DeleteComputer(context.Background(), store.BuiltInComputerID)

	if _, isProblem := problem.Message(inUse); !isProblem {
		t.Fatalf("expected a computer with bots kept, got %v", inUse)
	}
	if free != nil {
		t.Fatalf("expected an unused computer deleted, got %v", free)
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

func TestANewMachineNeedsANameAUserAndACheckedFingerprint(t *testing.T) {
	test := newFixture(t, "docker")
	valid := api.CreateMachineRequest{Name: "Laptop", Host: "laptop.local", User: "miko", Runtime: "podman", HostKey: testHostKey}
	broken := []func(request *api.CreateMachineRequest){
		func(request *api.CreateMachineRequest) { request.Name = " " },
		func(request *api.CreateMachineRequest) { request.Host = "" },
		func(request *api.CreateMachineRequest) { request.User = "" },
		func(request *api.CreateMachineRequest) { request.Runtime = "lxc" },
		func(request *api.CreateMachineRequest) { request.HostKey = "" },
		func(request *api.CreateMachineRequest) { request.Port = 70000 },
	}

	for index, breakIt := range broken {
		request := valid
		breakIt(&request)
		_, err := test.service.CreateMachine(context.Background(), request)
		if _, isProblem := problem.Message(err); !isProblem {
			t.Fatalf("case %d: expected a problem, got %v", index, err)
		}
	}
}

func TestANewComputerNeedsAGoodNameLimitsAndAMachine(t *testing.T) {
	test := newFixture(t, "docker")
	test.addUnreachableComputer(t)
	valid := NewComputer{Name: "builds", MachineID: "m-laptop", CPUs: 2, MemoryMB: 4096}
	broken := []func(request *NewComputer){
		func(request *NewComputer) { request.Name = "Builds Box" },
		func(request *NewComputer) { request.Name = "laptop" },
		func(request *NewComputer) { request.CPUs = 0.1 },
		func(request *NewComputer) { request.MemoryMB = 100 },
		func(request *NewComputer) { request.MachineID = "nowhere" },
	}

	for index, breakIt := range broken {
		request := valid
		breakIt(&request)
		_, err := test.service.CheckNewComputer(context.Background(), request)
		if _, isProblem := problem.Message(err); !isProblem {
			t.Fatalf("case %d: expected a problem, got %v", index, err)
		}
	}
	if _, err := test.service.CheckNewComputer(context.Background(), valid); err != nil {
		t.Fatalf("expected the valid computer accepted, got %v", err)
	}
}

func TestMachinesShowWhatTheirComputersTakeUp(t *testing.T) {
	test := newFixture(t, "docker")
	test.addUnreachableComputer(t)

	machines, err := test.service.Machines(context.Background())

	if err != nil || len(machines) != 2 {
		t.Fatalf("expected this machine and the laptop, got %+v, %v", machines, err)
	}
	laptop := machines[1]
	if laptop.CPUs != 8 || laptop.AssignedCPUs != 2 || laptop.AssignedMemoryMB != 4096 {
		t.Fatalf("expected 2 of 8 CPUs and 4 GB assigned, got %+v", laptop)
	}
}

func TestCreatingAComputerStartsItAndCountsItOnItsMachine(t *testing.T) {
	script, log := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 8, 16384)
	steps := []string{}

	created, err := test.service.CreateComputer(context.Background(), NewComputer{Name: "builds", MachineID: store.LocalMachineID, CPUs: 2, MemoryMB: 2048}, func(step string) { steps = append(steps, step) })

	if err != nil || created.Status != api.ComputerActive || created.Name != "builds" {
		t.Fatalf("expected an active computer, got %+v, %v", created, err)
	}
	if !strings.Contains(calls(t, log), "--cpus 2 --memory 2048m --memory-swap 2048m") || len(steps) == 0 {
		t.Fatalf("expected the container started with its limits and progress shown, got %q and %v", calls(t, log), steps)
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

func TestABotWithoutAComputerJoinsOneWithoutCopying(t *testing.T) {
	script, log := loggingRuntime(t)
	test := newFixture(t, script)
	test.addBot(t, "bot1")

	err := test.service.MoveAndWait(context.Background(), "bot1", store.BuiltInComputerID, func(string) {})
	nowOn, _ := test.store.BotComputer(context.Background(), "bot1")

	if err != nil || nowOn != store.BuiltInComputerID {
		t.Fatalf("expected bot1 on the built-in computer, got %q, %v", nowOn, err)
	}
	if strings.Contains(calls(t, log), "miko-export") {
		t.Fatalf("expected nothing copied, got %q", calls(t, log))
	}
}

func TestReleasingTheLastBotRetiresItsComputerButKeepsTheVolume(t *testing.T) {
	script, log := loggingRuntime(t)
	test := newFixture(t, script)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", store.BuiltInComputerID)

	err := test.service.Release(context.Background(), "bot1")
	record, _ := test.store.Computer(context.Background(), store.BuiltInComputerID)
	nowOn, _ := test.store.BotComputer(context.Background(), "bot1")

	if err != nil || nowOn != "" || !record.Released() {
		t.Fatalf("expected the bot without a computer and the computer released, got %q, %+v, %v", nowOn, record, err)
	}
	if !strings.Contains(calls(t, log), "rm --force miko-computer-test") || strings.Contains(calls(t, log), "volume") {
		t.Fatalf("expected the container removed and the volume kept, got %q", calls(t, log))
	}
}

func TestJoiningAReleasedComputerBringsItBack(t *testing.T) {
	script, _ := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 8, 16384)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", store.BuiltInComputerID)
	test.service.Release(context.Background(), "bot1")

	err := test.service.Assign(context.Background(), "bot1", store.BuiltInComputerID, func(string) {})
	record, _ := test.store.Computer(context.Background(), store.BuiltInComputerID)

	if err != nil || record.Released() {
		t.Fatalf("expected the computer active again, got %+v, %v", record, err)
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

func TestAServerWithoutItsOwnMachineHidesItAndItsComputers(t *testing.T) {
	test := newFixture(t, "docker")
	test.service.options.LocalOff = true

	machines, machinesErr := test.service.Machines(context.Background())
	computers, computersErr := test.service.Computers(context.Background())

	if machinesErr != nil || computersErr != nil || len(machines) != 0 || len(computers) != 0 {
		t.Fatalf("expected nothing listed, got %+v and %+v", machines, computers)
	}
}

func TestABotOnAComputerOfAnOffMachineIsOffline(t *testing.T) {
	test := newFixture(t, "docker")
	test.service.options.LocalOff = true
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", store.BuiltInComputerID)

	err := test.service.Reach(context.Background(), "bot1")

	if !computer.IsOffline(err) || errors.Is(err, computer.ErrNoComputer) {
		t.Fatalf("expected the bot's computer to be offline, got %v", err)
	}
}

func TestComputersOnAMachineCanUseAtMostEightyPercentOfIt(t *testing.T) {
	test := newFixture(t, "true")
	test.sizeLocal(t, 10, 10240)

	tooMuchCPU := NewComputer{Name: "big", MachineID: store.LocalMachineID, CPUs: 7, MemoryMB: 1024}
	tooMuchMemory := NewComputer{Name: "big", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 5000}
	fits := NewComputer{Name: "big", MachineID: store.LocalMachineID, CPUs: 6, MemoryMB: 4096}
	_, cpuErr := test.service.CheckNewComputer(context.Background(), tooMuchCPU)
	_, memoryErr := test.service.CheckNewComputer(context.Background(), tooMuchMemory)
	_, fitsErr := test.service.CheckNewComputer(context.Background(), fits)

	for _, err := range []error{cpuErr, memoryErr} {
		if message, isProblem := problem.Message(err); !isProblem || !strings.Contains(message, "80%") {
			t.Fatalf("expected a refusal naming the 80%% share, got %v", err)
		}
	}
	if fitsErr != nil {
		t.Fatalf("expected 6 CPUs and 4 GB next to main's 2 CPUs and 4 GB to fit, got %v", fitsErr)
	}
}

func TestAComputerCanGrowOnlyIntoTheRoomLeftOnItsMachine(t *testing.T) {
	test := newFixture(t, "true")
	test.sizeLocal(t, 10, 10240)

	_, tooBig := test.service.Resize(context.Background(), store.BuiltInComputerID, 9, 4096)
	resized, fits := test.service.Resize(context.Background(), store.BuiltInComputerID, 8, 8192)

	if _, isProblem := problem.Message(tooBig); !isProblem {
		t.Fatalf("expected 9 of 10 CPUs refused, got %v", tooBig)
	}
	if fits != nil || resized.CPUs != 8 {
		t.Fatalf("expected the computer to grow to 8 CPUs, its own share not counted twice, got %+v, %v", resized, fits)
	}
}

func TestAComputerCannotBeMadeOnAMachineOfUnknownSize(t *testing.T) {
	test := newFixture(t, "docker")

	_, err := test.service.CheckNewComputer(context.Background(), NewComputer{Name: "builds", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024})

	if message, isProblem := problem.Message(err); !isProblem || !strings.Contains(message, "how big") {
		t.Fatalf("expected a request to check the machine first, got %v", err)
	}
}
