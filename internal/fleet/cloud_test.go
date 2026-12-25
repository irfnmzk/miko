package fleet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

var errBoxGone = errors.New("box gone")

type fakeCloud struct {
	mutex     sync.Mutex
	dials     int
	deleted   []string
	createErr error
	dialErr   error
	created   int
	setups    int
	goneBoxes map[string]bool
}

func (fake *fakeCloud) deletedSandboxes() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return strings.Join(fake.deleted, " ")
}

func (fake *fakeCloud) dialed() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.dials
}

var joinTokenInCalls = regexp.MustCompile(`MIKO_JOIN_TOKEN=(\S+)`)

func newCloudFixture(t *testing.T) (savingFixture, *fakeCloud) {
	t.Helper()
	test := newSavingFixture(t)
	test.service.options.PublicURL = "https://miko.example.com"
	signer, err := test.service.signer()
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	hostKey, err := agent.LoadHostKey(filepath.Join(t.TempDir(), "host-key"))
	if err != nil {
		t.Fatalf("make host key: %v", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { listener.Close() })
	go serveSandbox(t.Context(), listener, agent.ServerConfig{HostKey: hostKey, ServerKey: signer.PublicKey()})
	fake := &fakeCloud{goneBoxes: map[string]bool{}}
	test.service.options.Cloud = &Cloud{
		Docker: []string{os.Args[0]},
		IsGone: func(err error) bool { return errors.Is(err, errBoxGone) },
		Setup: func(context.Context, *computer.Computer) error {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			fake.setups++
			return nil
		},
		Create: func(context.Context, string) (string, string, error) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			fake.created++
			return fmt.Sprintf("box-%d", fake.created), "team-01", fake.createErr
		},
		Dial: func(_ context.Context, sandboxID string, _ string) (net.Conn, error) {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			fake.dials++
			if fake.goneBoxes[sandboxID] {
				return nil, errBoxGone
			}
			if fake.dialErr != nil {
				return nil, fake.dialErr
			}
			return net.Dial("tcp", listener.Addr().String())
		},
		Delete: func(_ context.Context, sandboxID string, accountID string) error {
			fake.mutex.Lock()
			defer fake.mutex.Unlock()
			fake.deleted = append(fake.deleted, accountID+"/"+sandboxID)
			return nil
		},
	}
	if err := test.store.EnsureCloudMachine(t.Context(), test.service.options.Now()); err != nil {
		t.Fatalf("add cloud machine: %v", err)
	}
	return test, fake
}

func serveSandbox(ctx context.Context, listener net.Listener, config agent.ServerConfig) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		go agent.Serve(ctx, connection, config)
	}
}

func (test savingFixture) joinWhenStarted(t *testing.T) {
	t.Helper()
	endpoint := httptest.NewServer(agentEndpoints(test.service))
	t.Cleanup(endpoint.Close)
	state := t.TempDir()
	go func() {
		for t.Context().Err() == nil {
			content, _ := os.ReadFile(filepath.Join(test.state, "calls"))
			if found := joinTokenInCalls.FindSubmatch(content); found != nil {
				agent.Start(t.Context(), agent.Settings{Server: endpoint.URL, JoinToken: string(found[1]), StateFolder: state, Image: "test"})
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
}

func (test savingFixture) createCloudComputer(t *testing.T) (api.Computer, error) {
	t.Helper()
	return test.service.CreateComputer(t.Context(), NewComputer{OwnerID: "irfan", Name: "builds", MachineID: store.CloudMachineID, CPUs: 2, MemoryMB: 4096}, func(string) {})
}

func newRunningCloudComputer(t *testing.T) (savingFixture, *fakeCloud, string) {
	t.Helper()
	test, fake := newCloudFixture(t)
	test.joinWhenStarted(t)
	created, err := test.createCloudComputer(t)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitUntil(t, "the cloud computer is up", func() bool { return test.service.isCloudUp(created.ID) })
	return test, fake, created.ID
}

func (service *Service) isCloudUp(computerID string) bool {
	return service.isConnected(computerID) && service.cloudStateOf(computerID).Step == ""
}

func (service *Service) hasCloudProblem(computerID string) bool {
	return service.cloudStateOf(computerID).Problem != ""
}

func TestACloudComputerStartsInItsOwnSandboxWithoutLimits(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)

	record, _ := test.store.Computer(t.Context(), computerID)
	if record.SandboxID != "box-1" || record.SandboxAccount != "team-01" || record.SandboxHostKey == "" {
		t.Fatalf("expected the sandbox saved, got %+v", record)
	}
	started := calls(t, filepath.Join(test.state, "calls"))
	if !strings.Contains(started, "--name miko-computer-"+computerID) || !strings.Contains(started, "MIKO_SERVER=https://miko.example.com ") {
		t.Fatalf("expected the container told where miko is, got %s", started)
	}
	for _, limit := range []string{"--cpus", "--memory", "--pids-limit"} {
		if strings.Contains(started, limit) {
			t.Fatalf("expected no %s, got %s", limit, started)
		}
	}
}

func TestAConnectedCloudComputerIsUsedWithoutTheSandboxTunnel(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	before := fake.dialed()
	note := filepath.Join(t.TempDir(), "note.txt")
	os.WriteFile(note, []byte("hello from the cloud"), 0o600)

	opened, err := test.service.computer(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	content, err := opened.ReadFile(t.Context(), note)

	if err != nil || string(content) != "hello from the cloud" {
		t.Fatalf("read %q, %v", content, err)
	}
	if fake.dialed() != before {
		t.Fatal("the file went through the sandbox tunnel")
	}
}

func TestACloudComputerThatIsNotConnectedIsSleepingUntilItIsUsed(t *testing.T) {
	test, fake := newCloudFixture(t)
	now := time.Now()
	record := store.Computer{ID: "asleep", OwnerID: "irfan", Name: "asleep", MachineID: store.CloudMachineID, SandboxID: "box-1", SandboxAccount: "team-01", CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateComputer(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	opened, err := test.service.computer(t.Context(), record.ID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}

	attachErr := opened.Attach(t.Context(), "bot1", "token")
	reachErr := opened.Reachable(t.Context())

	if !errors.Is(attachErr, computer.ErrComputerSleeping) || reachErr != nil {
		t.Fatalf("got %v and %v", attachErr, reachErr)
	}
	if fake.dialed() != 0 {
		t.Fatal("looking at the computer woke its sandbox")
	}
}

func TestAComputerThatJustFailedToConnectFailsFastUntilItIsTimeToRetry(t *testing.T) {
	test, fake := newCloudFixture(t)
	now := time.Now()
	record := store.Computer{ID: "lost", OwnerID: "irfan", Name: "lost", MachineID: store.CloudMachineID, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateComputer(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	fake.dialErr = errors.New("no way in")
	test.service.rememberFailedJoin(record.ID)

	soon := test.service.wakeCloudComputer(t.Context(), record.ID, func(string) {})
	dialedSoon := fake.dialed()
	*test.clock = test.clock.Add(cloudRetryAfter)
	test.service.wakeCloudComputer(t.Context(), record.ID, func(string) {})

	if !strings.Contains(describe(soon), "couldn't reach miko at https://miko.example.com") || dialedSoon != 0 {
		t.Fatalf("got %v after %d dials", soon, dialedSoon)
	}
	if fake.dialed() == 0 {
		t.Fatal("expected another try after a minute")
	}
}

func TestDeletingACloudComputerDeletesItsSandbox(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)

	if err := test.service.DeleteComputer(t.Context(), computerID, DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if fake.deletedSandboxes() != "team-01/box-1" || test.service.isConnected(computerID) {
		t.Fatalf("deleted %q", fake.deletedSandboxes())
	}
}

func TestACloudComputerThatCannotStartStaysWithItsProblemAndLeavesNoSandbox(t *testing.T) {
	test, fake := newCloudFixture(t)
	fake.dialErr = errors.New("no way in")

	created, err := test.createCloudComputer(t)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitUntil(t, "the failure is shown", func() bool { return test.service.hasCloudProblem(created.ID) })

	summary, _ := test.service.summary(t.Context(), mustComputer(t, test, created.ID))
	if !strings.Contains(summary.Problem, "Kiro cloud isn't available") {
		t.Fatalf("got %+v", summary)
	}
	if fake.deletedSandboxes() != "team-01/box-1" {
		t.Fatalf("deleted %q", fake.deletedSandboxes())
	}
}

func TestCreatingACloudComputerAnswersAtOnceAndFinishesInTheBackground(t *testing.T) {
	test, _ := newCloudFixture(t)
	test.joinWhenStarted(t)
	requestContext, endRequest := context.WithCancel(t.Context())

	created, err := test.service.CreateComputer(requestContext, NewComputer{OwnerID: "irfan", Name: "quick", MachineID: store.CloudMachineID}, func(string) {})
	endRequest()

	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitUntil(t, "the computer is up although the request ended", func() bool { return test.service.isCloudUp(created.ID) })
}

func TestACloudComputerNeedsMikosPublicAddress(t *testing.T) {
	test, _ := newCloudFixture(t)
	test.service.options.PublicURL = "http://127.0.0.1:7420"

	if _, err := test.createCloudComputer(t); !errors.Is(err, errCloudNeedsAddress) {
		t.Fatalf("got %v", err)
	}
}

func TestWithoutTheCloudItsMachineAndComputersAreHiddenAndOffline(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)
	test.service.forget(computerID)
	test.service.options.Cloud = nil

	machines, _ := test.service.Machines(t.Context())
	computers, _ := test.service.Computers(t.Context())
	_, openErr := test.service.computer(t.Context(), computerID)
	_, createErr := test.createCloudComputer(t)

	for _, machine := range machines {
		if machine.Kind == api.MachineCloud {
			t.Fatal("the cloud machine is listed")
		}
	}
	for _, each := range computers {
		if each.ID == computerID {
			t.Fatal("the cloud computer is listed")
		}
	}
	if !computer.IsOffline(openErr) || createErr == nil {
		t.Fatalf("got %v and %v", openErr, createErr)
	}
}

func TestACloudComputerCannotBeResized(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)

	if _, err := test.service.Resize(t.Context(), computerID, 4, 8192); !errors.Is(err, errCloudFixedSize) {
		t.Fatalf("got %v", err)
	}
}

func TestEverythingInASandboxSharesOneTunnelUntilTheLastUserLeaves(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	before := fake.dialed()

	first, releaseFirst, firstErr := test.service.OpenSandbox(t.Context(), computerID)
	second, releaseSecond, secondErr := test.service.OpenSandbox(t.Context(), computerID)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("open: %v, %v", firstErr, secondErr)
	}
	first.Run(t.Context(), nil, "ps")
	releaseFirst()
	releaseFirst()
	second.Run(t.Context(), nil, "ps")

	if first != second || fake.dialed() != before+1 {
		t.Fatalf("dialed %d times", fake.dialed()-before)
	}
	releaseSecond()
	if test.service.sandboxFor(computerID).host != nil {
		t.Fatal("the tunnel stayed open")
	}
}

func TestOnlyFoldersOfBotsOnACloudComputerBelongToTheCloud(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "cloudy", "irfan", computerID)
	test.addBotOn(t, "grounded", "irfan", "")
	folder := func(botID string) string { return filepath.Join(test.service.options.HostRoot, botID, "home") }

	found, onCloud := test.service.CloudComputerOf(t.Context(), folder("cloudy"))
	_, grounded := test.service.CloudComputerOf(t.Context(), folder("grounded"))
	test.service.options.Cloud = nil
	_, withoutFlag := test.service.CloudComputerOf(t.Context(), folder("cloudy"))

	if !onCloud || found != computerID || grounded || withoutFlag {
		t.Fatalf("got %q, %v, %v, %v", found, onCloud, grounded, withoutFlag)
	}
}

func (fake *fakeCloud) lose(sandboxID string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.goneBoxes[sandboxID] = true
}

func TestALostSandboxIsReplacedAndItsBotsAreRestoredAgain(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.markRestored("bot1", computerID)
	fake.lose("box-1")

	host, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil || host == nil {
		t.Fatalf("open: %v", err)
	}
	defer release()

	record, _ := test.store.Computer(t.Context(), computerID)
	if record.SandboxID != "box-2" || record.SandboxHostKey == "" {
		t.Fatalf("expected a new sandbox, got %+v", record)
	}
	if test.service.isRestored("bot1", computerID) {
		t.Fatal("the bot's files would not be restored in the new sandbox")
	}
}

func TestATunnelProblemIsNotTakenForALostSandbox(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	fake.mutex.Lock()
	fake.dialErr = errors.New("network down")
	fake.mutex.Unlock()

	_, _, err := test.service.OpenSandbox(t.Context(), computerID)

	record, _ := test.store.Computer(t.Context(), computerID)
	if err == nil || record.SandboxID != "box-1" || fake.created != 1 {
		t.Fatalf("got %v, %s", err, record.SandboxID)
	}
}

func TestASandboxThatWasResetIsTrustedAgainWithItsNewKey(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)
	record, _ := test.store.Computer(t.Context(), computerID)
	realKey := record.SandboxHostKey
	record.SandboxHostKey = testHostKey
	test.store.UpdateComputer(t.Context(), record)

	_, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer release()

	if record, _ = test.store.Computer(t.Context(), computerID); record.SandboxHostKey != realKey {
		t.Fatalf("got key %s", record.SandboxHostKey)
	}
}

func TestSavingInTheBackgroundDoesNotWakeASleepingComputer(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.dropTunnel(computerID)
	before := fake.dialed()
	test.service.saves.mutex.Lock()
	test.service.saves.dirty["bot1"] = test.clock.Add(-SaveQuietTime)
	test.service.saves.mutex.Unlock()
	if !test.service.isAsleep(t.Context(), "bot1") {
		t.Skip("the computer reconnected first")
	}

	test.service.SaveQuietBots(t.Context())
	test.service.SaveDirtyBots(t.Context())

	if fake.dialed() != before || !test.service.isDirty("bot1") {
		t.Fatal("expected the save to wait until the computer is used")
	}
}

func TestAComputerStaysAwakeWhileItsBotWorks(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.takeDirty("bot1")
	busy := true
	test.service.SetBotHooks(func(context.Context, string) bool { return busy }, func(context.Context, string) {})

	whileWorking := test.service.readyToSleep(t.Context(), computerID)
	busy = false
	whenDone := test.service.readyToSleep(t.Context(), computerID)

	if whileWorking || !whenDone {
		t.Fatalf("got %v and %v", whileWorking, whenDone)
	}
}

func TestWakingAComputerLeavesATunnelInUseAlone(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	inUse, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer release()
	dialed := fake.dialed()

	for range 3 {
		_, done, err := test.service.OpenSandbox(t.Context(), computerID)
		if err != nil {
			t.Fatalf("open again: %v", err)
		}
		done()
	}

	if _, err := inUse.Run(t.Context(), nil, "ps"); err != nil || fake.dialed() != dialed {
		t.Fatalf("got %v after %d more dials", err, fake.dialed()-dialed)
	}
}

func TestASandboxLostWhileInUseIsReplacedForTheNextUser(t *testing.T) {
	test, _, computerID := newRunningCloudComputer(t)
	_, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer release()
	test.service.options.Cloud.IsGone = func(err error) bool { return true }
	test.service.sandboxFor(computerID).gone.Store(true)
	record, _ := test.store.Computer(t.Context(), computerID)
	record.SandboxID = ""
	test.store.UpdateComputer(t.Context(), record)

	_, releaseNext, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open again: %v", err)
	}
	defer releaseNext()

	if record, _ = test.store.Computer(t.Context(), computerID); record.SandboxID != "box-2" {
		t.Fatalf("got %s", record.SandboxID)
	}
}

func TestACloudComputerGetsFullDockerAndTheBotIsToldSo(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)

	started := calls(t, filepath.Join(test.state, "calls"))
	described, err := test.service.Describe(t.Context(), computerID)

	name := ContainerName(computerID)
	for _, expected := range []string{"--privileged", "--volume " + name + "-docker:/var/lib/docker"} {
		if !strings.Contains(started, expected) {
			t.Fatalf("expected %q, got %s", expected, started)
		}
	}
	fake.mutex.Lock()
	setups := fake.setups
	fake.mutex.Unlock()
	if setups == 0 {
		t.Fatal("expected Docker set up once the computer connected")
	}
	if err != nil || !strings.Contains(described, "Docker with docker compose ready") {
		t.Fatalf("got %q, %v", described, err)
	}
}

func TestAWakeShowsItsStepsAndAFailureStaysVisibleUntilTheNextWake(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.dropTunnel(computerID)
	steps := []string{}
	fake.mutex.Lock()
	fake.dialErr = errors.New("network down")
	fake.mutex.Unlock()
	opened, _ := test.service.computer(t.Context(), computerID)

	err := opened.EnsureWithProgress(t.Context(), func(step string) {
		steps = append(steps, test.service.CloudStateOfBot(t.Context(), "bot1").Step)
	})
	failed := test.service.CloudStateOfBot(t.Context(), "bot1")
	summary, _ := test.service.summary(t.Context(), mustComputer(t, test, computerID))

	if err == nil || len(steps) == 0 || steps[0] != "Waking the computer…" {
		t.Fatalf("got %v with steps %v", err, steps)
	}
	if failed.Step != "" || !strings.Contains(failed.Problem, "network down") || summary.Problem != failed.Problem || summary.Status != api.ComputerAsleep {
		t.Fatalf("got %+v and %+v", failed, summary)
	}
}

func TestBotsAreToldWhenTheirSandboxWasLost(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.SetSessions(session.NewService(session.Options{Store: test.store, Publisher: quietPublisher{}, Harnesses: []harness.Harness{idleHarness{}}}))
	fake.lose("box-1")

	_, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	release()

	if !strings.Contains(test.noticesOf(t, "bot1"), "starting a new one") {
		t.Fatalf("got notices %q", test.noticesOf(t, "bot1"))
	}
}

func mustComputer(t *testing.T, test savingFixture, computerID string) store.Computer {
	t.Helper()
	record, err := test.store.Computer(t.Context(), computerID)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

type quietPublisher struct{}

func (quietPublisher) Publish(api.Event) {}

func (test savingFixture) noticesOf(t *testing.T, botID string) string {
	t.Helper()
	bot, err := test.store.Bot(t.Context(), botID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := test.store.Items(t.Context(), bot.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	notices := []string{}
	for _, item := range items {
		if item.Kind == store.ItemNotice {
			notices = append(notices, item.Text)
		}
	}
	return strings.Join(notices, " | ")
}

type idleHarness struct{}

func (idleHarness) ID() string                              { return "idle" }
func (idleHarness) CostUnit() string                        { return harness.UnitCredits }
func (idleHarness) Catalog(context.Context) harness.Catalog { return harness.Catalog{ID: "idle"} }
func (idleHarness) NewSession(context.Context, harness.Setup) (string, error) {
	return "", errors.New("idle harness")
}
func (idleHarness) ResumeSession(context.Context, string, harness.Setup) error { return nil }
func (idleHarness) Configure(context.Context, string, harness.Selection) error { return nil }
func (idleHarness) Prompt(context.Context, string, harness.Prompt) (harness.StopReason, error) {
	return harness.StopEndTurn, nil
}
func (idleHarness) CanSteer() bool                                   { return false }
func (idleHarness) Steer(context.Context, string, string) error      { return nil }
func (idleHarness) TakeBackSteers(context.Context, string) []string  { return nil }
func (idleHarness) RunCommand(context.Context, string, string) error { return nil }
func (idleHarness) Cancel(string) error                              { return nil }
func (idleHarness) Close(context.Context) error                      { return nil }

func TestANewSandboxIsNamedAsSuchAndNotHiddenBehindAGeneralWakeStep(t *testing.T) {
	test, fake, computerID := newRunningCloudComputer(t)
	test.addBotOn(t, "bot1", "irfan", computerID)
	test.service.dropTunnel(computerID)
	fake.lose("box-1")
	seen := []string{}
	test.service.SetBotHooks(func(context.Context, string) bool { return false }, func(ctx context.Context, botID string) {
		if step := test.service.CloudStateOfBot(ctx, botID).Step; step != "" && (len(seen) == 0 || seen[len(seen)-1] != step) {
			seen = append(seen, step)
		}
	})

	_, release, err := test.service.OpenSandbox(t.Context(), computerID)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	release()
	opened, _ := test.service.computer(t.Context(), computerID)
	opened.Ensure(t.Context())

	if len(seen) < 2 || seen[0] != wakingStep || seen[1] != newSandboxStep || slices.Contains(seen[2:], wakingStep) {
		t.Fatalf("got steps %v", seen)
	}
}
