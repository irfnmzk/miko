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
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

func newPCFixture(t *testing.T) (fixture, string) {
	t.Helper()
	return newPCFixtureWithContainers(t, "docker")
}

func newPCFixtureWithContainers(t *testing.T, containerCommand string) (fixture, string) {
	t.Helper()
	test := newFixture(t, containerCommand)
	base := t.TempDir()
	test.service.options.ThisPC = true
	test.service.options.PCRoot = computer.PCDataFolder("local")
	test.service.options.PCBase = base
	if err := test.service.Open(context.Background()); err != nil {
		t.Fatalf("open: %v", err)
	}
	return test, filepath.Join(base, computer.MikoFolderName)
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

func TestABotOnThisPCWorksInAFolderNamedAfterIt(t *testing.T) {
	test, mikoFolder := newPCFixture(t)
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", store.ThisPCID, func(string) {}); err != nil {
		t.Fatalf("join this pc: %v", err)
	}
	home, onPC := test.service.PCHome(context.Background(), "bot1")
	if !onPC || home != filepath.Join(mikoFolder, "bot1") {
		t.Fatalf("home = %q, on pc %v", home, onPC)
	}
}

func TestABotMovesStraightBetweenAPCAndAContainer(t *testing.T) {
	needsUnixTrue(t)
	test, _ := newPCFixtureWithContainers(t, "true")
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", store.ThisPCID, func(string) {}); err != nil {
		t.Fatalf("join this pc: %v", err)
	}
	err := test.service.MoveAndWait(context.Background(), "bot1", store.BuiltInComputerID, func(string) {})
	nowOn, _ := test.store.BotComputer(context.Background(), "bot1")
	if err != nil || nowOn != store.BuiltInComputerID {
		t.Fatalf("err = %v, on %s, want the move done", err, nowOn)
	}
}

func TestThisPCCannotBeDeletedOrResized(t *testing.T) {
	test, _ := newPCFixture(t)
	if err := test.service.DeleteComputer(context.Background(), store.ThisPCID, DeleteOptions{}); err == nil {
		t.Fatal("this pc was deleted")
	}
	if _, err := test.service.Resize(context.Background(), store.ThisPCID, 2, 4096); !errors.Is(err, errPCHasNoLimits) {
		t.Fatalf("resize err = %v", err)
	}
}

func TestARegisteredPCCanBeRenamed(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := test.addMember(t, "rina", store.RoleMember)
	joined, err := test.service.RegisterPC(ctx, "Windows PC")
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	renamed, err := test.service.RenamePC(ctx, joined.Computer.ID, "  Office PC  ")
	stored, storedErr := test.store.Computer(ctx, joined.Computer.ID)

	if err != nil || storedErr != nil || renamed.Name != "Office PC" || stored.Name != "Office PC" {
		t.Fatalf("rename = %+v, %v; stored = %+v, %v", renamed, err, stored, storedErr)
	}
}

func TestARegisteredPCCannotBeRenamedToAUsedName(t *testing.T) {
	test := newFixture(t, "docker")
	ctx := test.addMember(t, "rina", store.RoleMember)
	first, err := test.service.RegisterPC(ctx, "Windows PC")
	if err != nil {
		t.Fatalf("register first: %v", err)
	}
	second, err := test.service.RegisterPC(ctx, "Windows PC")
	if err != nil {
		t.Fatalf("register second: %v", err)
	}

	_, err = test.service.RenamePC(ctx, second.Computer.ID, first.Computer.Name)
	stored, storedErr := test.store.Computer(ctx, second.Computer.ID)

	if err == nil || !strings.Contains(err.Error(), "A computer named Windows PC already exists.") || storedErr != nil || stored.Name != second.Computer.Name {
		t.Fatalf("rename err = %v; stored = %+v, %v", err, stored, storedErr)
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

	want := filepath.Join(pcHome, "miko", "bot1")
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
	if err := test.service.DeleteComputer(context.Background(), join.Computer.ID, DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, found := findComputer(t, test.service, join.Computer.ID); found {
		t.Fatal("the deleted pc is still listed")
	}
}

func TestABotOnAPCIsToldWhereTheUsersOwnHomeIs(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	test, _ := newPCFixture(t)

	description, err := test.service.Describe(context.Background(), store.ThisPCID)

	if err != nil || !strings.Contains(description, "The user's own home folder is "+userHome) {
		t.Fatalf("description = %q, %v", description, err)
	}
}

func TestAWindowsPCWithPowerShellSevenIsDescribedThatWay(t *testing.T) {
	record := store.Computer{ID: "pc1", Name: "Desk", Kind: store.ComputerKindPC, AgentImage: "pc-windows-pwsh"}
	system, shell := pcSystemOf(record)
	description := describePC(record)
	if system != "windows" || shell != "pwsh" {
		t.Fatalf("system %q, shell %q", system, shell)
	}
	if !strings.Contains(description, "PowerShell 7") || !strings.Contains(description, "Write PowerShell, not bash") {
		t.Fatalf("description = %q", description)
	}
	linux, _ := pcSystemOf(store.Computer{AgentImage: "pc-linux"})
	if linux != "linux" || strings.Contains(describePC(store.Computer{ID: "pc2", AgentImage: "pc-linux"}), "Write PowerShell") {
		t.Fatal("a linux pc got windows guidance")
	}
}

func TestABotOnAWindowsPCGetsPowerShellAndOthersGetBash(t *testing.T) {
	test := newFixture(t, "true")
	ctx := context.Background()
	now := time.Now()
	test.store.CreateComputer(ctx, store.Computer{ID: "desk", Name: "Desk", Kind: store.ComputerKindPC, AgentImage: "pc-windows", CreatedAt: now, UpdatedAt: now})
	test.store.CreateComputer(ctx, store.Computer{ID: "laptop", Name: "Laptop", Kind: store.ComputerKindPC, AgentImage: "pc-linux", CreatedAt: now, UpdatedAt: now})
	test.addBot(t, "onwindows")
	test.addBot(t, "onlinux")
	test.addBot(t, "nowhere")
	test.store.SetBotComputer(ctx, "onwindows", "desk")
	test.store.SetBotComputer(ctx, "onlinux", "laptop")

	folderOf := func(botID string) string { return filepath.Join(test.service.options.HostRoot, botID, "home") }
	windows := test.service.ShellForFolder(ctx, folderOf("onwindows"))
	linux := test.service.ShellForFolder(ctx, folderOf("onlinux"))
	nowhere := test.service.ShellForFolder(ctx, folderOf("nowhere"))

	if windows != harness.ShellPowerShell || linux != harness.ShellBash || nowhere != harness.ShellBash {
		t.Fatalf("windows %s, linux %s, nowhere %s", windows, linux, nowhere)
	}
}

func TestAPCBotsPathsAreShownAsPathsOnThePC(t *testing.T) {
	test, mikoFolder := newPCFixture(t)
	test.addBot(t, "bot1")
	if err := test.service.MoveAndWait(context.Background(), "bot1", store.ThisPCID, func(string) {}); err != nil {
		t.Fatalf("join this pc: %v", err)
	}
	hostHome := filepath.Join(test.service.options.HostRoot, "bot1", "home")

	inHome, _ := test.service.PathOnPC(context.Background(), "bot1", filepath.Join(hostHome, "notes", "a.md"))
	encoded, _ := test.service.PathOnPC(context.Background(), "bot1", hostHome+`/C%3A%5CUsers%5Cme%5CCargo.toml`)
	_, outside := test.service.PathOnPC(context.Background(), "bot1", "/etc/hosts")

	if inHome != filepath.Join(mikoFolder, "bot1", "notes", "a.md") || encoded != `C:\Users\me\Cargo.toml` || outside {
		t.Fatalf("in home %q, encoded %q, outside %v", inHome, encoded, outside)
	}
}
