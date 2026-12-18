package computer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
)

const fakeDockerVariable = "MIKO_FAKE_DOCKER_STATE"

func TestMain(m *testing.M) {
	if state := os.Getenv(fakeDockerVariable); state != "" {
		os.Exit(runFakeDocker(state, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func runFakeDocker(state string, arguments []string) int {
	logCall(state, arguments)
	containerFile := filepath.Join(state, "container")
	switch {
	case slices.Equal(arguments[:2], []string{"container", "inspect"}):
		content, err := os.ReadFile(containerFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: no such container")
			return 1
		}
		fmt.Print(string(content))
	case slices.Equal(arguments[:2], []string{"image", "inspect"}):
		if _, err := os.Stat(filepath.Join(state, "image")); err != nil {
			return 1
		}
	case arguments[0] == "pull":
		os.WriteFile(filepath.Join(state, "image"), nil, 0o600)
	case slices.Equal(arguments[:2], []string{"network", "inspect"}):
		if _, err := os.Stat(filepath.Join(state, "network")); err != nil {
			return 1
		}
	case slices.Equal(arguments[:2], []string{"network", "create"}):
		os.WriteFile(filepath.Join(state, "network"), nil, 0o600)
	case arguments[0] == "run":
		spec := strings.TrimPrefix(valueAfter(arguments, "--label"), specLabel+"=")
		os.WriteFile(containerFile, []byte("true "+spec), 0o600)
	case arguments[0] == "rm":
		os.Remove(containerFile)
	case arguments[0] == "stop":
		content, _ := os.ReadFile(containerFile)
		os.WriteFile(containerFile, []byte(strings.Replace(string(content), "true", "false", 1)), 0o600)
	case arguments[0] == "start":
		content, _ := os.ReadFile(containerFile)
		os.WriteFile(containerFile, []byte(strings.Replace(string(content), "false", "true", 1)), 0o600)
	case arguments[0] == "port":
		fmt.Println("0.0.0.0:41000")
		fmt.Println("127.0.0.1:41001")
	case arguments[0] == "exec":
		return fakeExec(state, arguments)
	}
	return 0
}

func fakeExec(state string, arguments []string) int {
	boxFile := func(path string) string { return filepath.Join(state, "box", filepath.FromSlash(path)) }
	switch {
	case slices.Contains(arguments, "cat"):
		content, err := os.ReadFile(boxFile(arguments[len(arguments)-1]))
		if err != nil {
			fmt.Fprintf(os.Stderr, "cat: %s: No such file or directory\n", arguments[len(arguments)-1])
			return 1
		}
		os.Stdout.Write(content)
	case slices.Contains(arguments, "miko-write"):
		target := boxFile(arguments[len(arguments)-1])
		os.MkdirAll(filepath.Dir(target), 0o700)
		content, _ := io.ReadAll(os.Stdin)
		os.WriteFile(target, content, 0o600)
	case slices.Contains(arguments, "miko-desktop"):
		return fakeDesktop(state, arguments[slices.Index(arguments, "miko-desktop")+1:])
	case slices.Contains(arguments, "miko-run"):
		line := arguments[slices.Index(arguments, "miko-run")+1]
		if line == "show input" {
			input, _ := io.ReadAll(os.Stdin)
			fmt.Print(strings.ReplaceAll(string(input), "\x00", "\n"))
			return 0
		}
		if line == "wait forever" {
			time.Sleep(time.Minute)
		}
		fmt.Println("ran " + line)
		return 3
	}
	return 0
}

func fakeDesktop(state string, arguments []string) int {
	awakeFile := func(botID string) string { return filepath.Join(state, "awake-"+botID) }
	switch arguments[0] {
	case "ensure":
		os.WriteFile(awakeFile(arguments[1]), nil, 0o600)
	case "attach":
		if _, err := os.Stat(awakeFile(arguments[1])); err != nil {
			fmt.Fprintln(os.Stderr, "the computer is sleeping")
			return sleepingExitCode
		}
	case "tick":
		content, _ := os.ReadFile(filepath.Join(state, "tick"))
		os.Stdout.Write(content)
		return 0
	}
	fmt.Println("2 9223")
	return 0
}

func valueAfter(arguments []string, flag string) string {
	index := slices.Index(arguments, flag)
	if index < 0 || index+1 >= len(arguments) {
		return ""
	}
	return arguments[index+1]
}

func logCall(state string, arguments []string) {
	file, err := os.OpenFile(filepath.Join(state, "calls"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	fmt.Fprintln(file, strings.Join(arguments, " "))
}

type fakeDocker struct {
	state    string
	computer *Computer
}

func newFakeDocker(t *testing.T) *fakeDocker {
	needsPOSIXShell(t)
	t.Helper()
	state := t.TempDir()
	t.Setenv(fakeDockerVariable, state)
	computer := New(testOptions())
	t.Cleanup(computer.Close)
	return &fakeDocker{state: state, computer: computer}
}

func testOptions() Options {
	return Options{
		Command: os.Args[0], Image: "miko-computer:test", Name: "miko-computer-test", CPUs: 2, MemoryMB: 4096,
		Volume: "miko-computer-test-home", Network: "miko-computer-test-network", HostRoot: filepath.FromSlash("/home/user/.miko/bots"),
	}
}

func (fake *fakeDocker) existing(running bool, spec string) {
	os.WriteFile(filepath.Join(fake.state, "container"), []byte(fmt.Sprintf("%v %s", running, spec)), 0o600)
}

func (fake *fakeDocker) running() {
	fake.existing(true, fake.computer.spec())
}

func (fake *fakeDocker) calls() []string {
	content, _ := os.ReadFile(filepath.Join(fake.state, "calls"))
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func (fake *fakeDocker) calledWith(prefix string) bool {
	return slices.ContainsFunc(fake.calls(), func(call string) bool { return strings.HasPrefix(call, prefix) })
}

func TestTheComputerIsPulledAndCreatedWithItsLimitsAndNetwork(t *testing.T) {
	fake := newFakeDocker(t)

	if err := fake.computer.Ensure(context.Background()); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	if !fake.calledWith("pull miko-computer:test") || fake.calledWith("build") {
		t.Fatalf("expected the image pulled and never built, got %v", fake.calls())
	}
	if !fake.calledWith("network create miko-computer-test-network") {
		t.Fatalf("expected the computer's own network, got %v", fake.calls())
	}
	expected := "--hostname miko-computer --init --network miko-computer-test-network --volume miko-computer-test-home:/home/miko --shm-size 1g --pids-limit 2048 --publish 127.0.0.1::6080 --cpus 2 --memory 4096m --memory-swap 4096m miko-computer:test"
	if !fake.calledWith("run --detach --name miko-computer-test --label miko.spec=" + fake.computer.spec() + " " + expected) {
		t.Fatalf("expected %q in %v", expected, fake.calls())
	}
}

func TestAnImageAlreadyOnTheMachineIsNotPulledAgain(t *testing.T) {
	fake := newFakeDocker(t)
	os.WriteFile(filepath.Join(fake.state, "image"), nil, 0o600)

	fake.computer.Ensure(context.Background())

	if fake.calledWith("pull") || !fake.calledWith("run --detach") {
		t.Fatalf("expected the computer created from the image on hand, got %v", fake.calls())
	}
}

func TestALocalImageIsNeverPulled(t *testing.T) {
	fake := newFakeDocker(t)
	options := testOptions()
	options.LocalImage = true
	fake.computer = New(options)

	err := fake.computer.Ensure(context.Background())

	if !IsOffline(err) || !strings.Contains(err.Error(), "make computer-image") || fake.calledWith("pull") {
		t.Fatalf("expected an offline computer pointing at make computer-image, got %v and %v", err, fake.calls())
	}
}

func TestARunningComputerIsReusedWithoutAskingAgain(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	fake.computer.Ensure(context.Background())
	fake.computer.Ensure(context.Background())

	if len(fake.calls()) != 2 || fake.calledWith("run") || !fake.calledWith("update --cpus 2 --memory 4096m --memory-swap 4096m miko-computer-test") {
		t.Fatalf("expected one inspect and one limits update, got %v", fake.calls())
	}
}

func TestAStoppedComputerIsStarted(t *testing.T) {
	fake := newFakeDocker(t)
	fake.existing(false, fake.computer.spec())

	fake.computer.Ensure(context.Background())

	if !fake.calledWith("start miko-computer-test") || fake.calledWith("run") {
		t.Fatalf("expected a start and no new computer, got %v", fake.calls())
	}
}

func TestStoppingARunningComputerStopsItsContainer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	err := fake.computer.Stop(context.Background())

	if err != nil || !fake.calledWith("stop --time 5 miko-computer-test") {
		t.Fatalf("expected the container stopped, got %v and %v", err, fake.calls())
	}
}

func TestStoppingLeavesAStoppedOrMissingComputerAlone(t *testing.T) {
	for _, prepare := range []func(fake *fakeDocker){
		func(fake *fakeDocker) { fake.existing(false, fake.computer.spec()) },
		func(fake *fakeDocker) {},
	} {
		fake := newFakeDocker(t)
		prepare(fake)

		err := fake.computer.Stop(context.Background())

		if err != nil || fake.calledWith("stop") {
			t.Fatalf("expected nothing stopped, got %v and %v", err, fake.calls())
		}
	}
}

func TestAComputerStartsAgainAfterItWasStopped(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	fake.computer.Ensure(context.Background())

	fake.computer.Stop(context.Background())
	fake.computer.Ensure(context.Background())

	if !fake.calledWith("start miko-computer-test") {
		t.Fatalf("expected the stopped computer started again, got %v", fake.calls())
	}
}

func TestANewImageReplacesTheComputerButKeepsItsVolume(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	options := testOptions()
	options.Image = "miko-computer:next"
	fake.computer = New(options)

	fake.computer.Ensure(context.Background())

	if !fake.calledWith("pull miko-computer:next") || !fake.calledWith("rm --force miko-computer-test") || !fake.calledWith("run --detach") {
		t.Fatalf("expected the new image pulled, the old computer removed and a new one created, got %v", fake.calls())
	}
	if fake.calledWith("volume") {
		t.Fatalf("the volume must never be touched, got %v", fake.calls())
	}
}

func TestResizingUpdatesTheRunningComputerWithoutReplacingIt(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	err := fake.computer.Resize(context.Background(), 4, 8192)

	if err != nil || !fake.calledWith("update --cpus 4 --memory 8192m --memory-swap 8192m miko-computer-test") || fake.calledWith("rm") {
		t.Fatalf("expected the limits updated in place, got %v and %v", err, fake.calls())
	}
}

func TestAComputerWithoutLimitsGetsNoLimitFlags(t *testing.T) {
	fake := newFakeDocker(t)
	options := testOptions()
	options.CPUs, options.MemoryMB = 0, 0
	fake.computer = New(options)

	fake.computer.Ensure(context.Background())

	if fake.calledWith("update") || strings.Contains(strings.Join(fake.calls(), "\n"), "--cpus") {
		t.Fatalf("expected no limit flags, got %v", fake.calls())
	}
}

func TestAnAwakeBotsScreenIsReachedThroughTheLoopbackGateway(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	fake.computer.Desktop(context.Background(), "bot1", "token1")

	url, err := fake.computer.ScreenURL(context.Background(), "bot1", "token1")

	if err != nil || url != "ws://127.0.0.1:41001/websockify?token=token1" {
		t.Fatalf("expected the loopback gateway with the bot's token, got %q (%v)", url, err)
	}
	if !fake.calledWith("exec miko-computer-test miko-desktop attach bot1 token1") {
		t.Fatalf("expected the screen to attach to the bot's desktop, got %v", fake.calls())
	}
}

func TestADesktopReportsItsDisplayAndBrowserPort(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	desktop, err := fake.computer.Desktop(context.Background(), "bot1", "token1")

	if err != nil || desktop != (Desktop{Display: 2, DebugPort: 9223}) {
		t.Fatalf("unexpected desktop %+v (%v)", desktop, err)
	}
}

func TestOddBotIDsNeverReachTheComputer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	_, err := fake.computer.Desktop(context.Background(), "../etc", "token1")

	if err == nil || fake.calledWith("exec") {
		t.Fatalf("expected the id refused before any exec, got %v and %v", err, fake.calls())
	}
}

func TestTheDefaultImageIsThePublishedOneForThisVersion(t *testing.T) {
	image := Image()

	if image != ImageRepository+":"+ImageTag || New(Options{}).options.Image != image {
		t.Fatalf("unexpected default image %q", image)
	}
}

func TestCommandsRunThroughDockerExecOnAMachineAndDirectlyOnAStandaloneComputer(t *testing.T) {
	run := execution{input: strings.NewReader(""), root: true, environment: []string{"A=1"}}
	onMachine := New(testOptions()).insideArguments(run, []string{"cat", "file"})
	standalone := New(Options{Standalone: true}).insideArguments(run, []string{"cat", "file"})

	if !slices.Equal(onMachine, []string{"exec", "--interactive", "--user", "root", "--env", "A=1", "miko-computer-test", "cat", "file"}) {
		t.Fatalf("unexpected machine arguments %q", onMachine)
	}
	if !slices.Equal(standalone, []string{"sudo", "--non-interactive", "env", "A=1", "cat", "file"}) {
		t.Fatalf("unexpected standalone arguments %q", standalone)
	}
}

func TestFilesAreWrittenAndReadInsideTheComputer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	ctx := context.Background()

	if err := fake.computer.WriteFile(ctx, "/home/user/.miko/bots/abc/home/MEMORY.md", strings.NewReader("- likes tea\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	content, err := fake.computer.ReadFile(ctx, "/home/user/.miko/bots/abc/home/MEMORY.md")

	if err != nil || string(content) != "- likes tea\n" {
		t.Fatalf("expected the memory back, got %q (%v)", content, err)
	}
	if _, err := os.Stat(filepath.Join(fake.state, "box", "home", "miko", "bots", "abc", "home", "MEMORY.md")); err != nil {
		t.Fatalf("expected the file at the computer's path: %v", err)
	}
}

func TestReadingAMissingFileSaysItIsNotFound(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	_, err := fake.computer.ReadFile(context.Background(), "/home/user/.miko/bots/abc/home/nothing.md")

	if !errors.Is(err, harness.ErrFileNotFound) {
		t.Fatalf("expected file not found, got %v", err)
	}
}

func TestACommandRunsInItsFolderWithItsEnvironment(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	process, err := fake.computer.Start(context.Background(), harness.MachineCommand{
		Line: "make test", Directory: "/home/user/.miko/bots/abc/home", Environment: []string{"KIRO_SESSION_ID=s1"},
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	if process.ExitCode() != 3 || string(process.Output()) != "ran make test\n" {
		t.Fatalf("expected output and exit code 3, got %q and %d", process.Output(), process.ExitCode())
	}
	call := fake.calls()[len(fake.calls())-1]
	if !strings.HasPrefix(call, "exec --env KIRO_SESSION_ID=s1 --env MIKO_BOT_ID=abc --env HOME=/home/miko/bots/abc/home miko-computer-test setsid --wait bash -c") || !strings.Contains(call, "miko-run make test /home/miko/bots/abc/home ") {
		t.Fatalf("unexpected exec call %q", call)
	}
}

func TestOnlyCommandsInABotsFolderAreToldWhichBotTheyBelongTo(t *testing.T) {
	cases := map[string]string{
		"/home/miko/bots/abc/home":         "abc",
		"/home/miko/bots/abc/home/repos/x": "abc",
		"/home/miko/bots/../bots/def/home": "def",
		"/home/miko":                       "",
		"/tmp":                             "",
		"/home/miko/bots/bad id/home":      "",
	}
	for boxPath, expected := range cases {
		botID, found := botOfBoxPath(boxPath)
		if botID != expected && found {
			t.Errorf("%s: expected %q, got %q", boxPath, expected, botID)
		}
		if found != (expected != "") {
			t.Errorf("%s: expected found=%v", boxPath, expected != "")
		}
	}
}

func TestABotsCommandHasItsOwnHomeEvenInsideAClone(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	process, err := fake.computer.Start(context.Background(), harness.MachineCommand{Line: "ls ~", Directory: "/home/user/.miko/bots/abc/home/repos/site"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	process.ExitCode()

	call := fake.calls()[len(fake.calls())-1]
	if !strings.Contains(call, "--env HOME=/home/miko/bots/abc/home ") {
		t.Fatalf("expected the bot's home as HOME, got %q", call)
	}
}

func TestACommandOutsideEveryBotKeepsTheComputersHome(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()

	process, err := fake.computer.Start(context.Background(), harness.MachineCommand{Line: "ls ~", Directory: "/tmp"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	process.ExitCode()

	call := fake.calls()[len(fake.calls())-1]
	if strings.Contains(call, "HOME=") {
		t.Fatalf("expected no HOME override, got %q", call)
	}
}

func TestKillingACommandKillsItInsideTheComputer(t *testing.T) {
	fake := newFakeDocker(t)
	fake.running()
	process, _ := fake.computer.Start(context.Background(), harness.MachineCommand{Line: "wait forever", Directory: "/home/user/.miko/bots/abc/home"})

	started := time.Now()
	process.Kill()

	if time.Since(started) > 15*time.Second {
		t.Fatal("kill took too long")
	}
	if !fake.calledWith("exec --user root miko-computer-test bash -c") {
		t.Fatalf("expected the process group killed inside the computer, got %v", fake.calls())
	}
}

func TestMissingDockerIsExplainedToTheUser(t *testing.T) {
	computer := New(Options{Command: "docker-that-is-not-installed", Image: "image", Name: "name"})

	err := computer.Ensure(context.Background())

	message, isProblem := problem.Message(err)
	if !isProblem || message != "Docker isn't installed on this machine." {
		t.Fatalf("expected a problem telling the user to install Docker, got %v", err)
	}
}

func TestAMissingRuntimeGivenByPathIsExplainedToTheUser(t *testing.T) {
	for command, expected := range map[string]string{
		"/nonexistent/docker": "Docker isn't installed on this machine.",
		"/nonexistent/podman": "Podman isn't installed on this machine.",
	} {
		computer := New(Options{Command: command, Image: "image", Name: "name"})

		message, isProblem := problem.Message(computer.Check(context.Background()))

		if !isProblem || message != expected {
			t.Fatalf("expected %q for %s, got %q", expected, command, message)
		}
	}
}

func TestTheOutputKeepsOnlyItsNewestBytes(t *testing.T) {
	buffer := newTailBuffer(5)

	buffer.Write([]byte("abc"))
	buffer.Write([]byte("defg"))

	if string(buffer.Bytes()) != "cdefg" {
		t.Fatalf("expected the newest five bytes, got %q", buffer.Bytes())
	}
}
