package kiro

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/kiro/cloud"
)

type fakeSandbox struct {
	mutex    sync.Mutex
	commands []string
	keys     []string
	closed   int
	home     string
}

func (fake *fakeSandbox) addChat(t *testing.T, chatID string, text string) {
	t.Helper()
	folder := filepath.Join(fake.home, ".kiro", "sessions", "folder", chatID)
	os.MkdirAll(folder, 0o700)
	if err := os.WriteFile(filepath.Join(folder, "session.json"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (fake *fakeSandbox) chat(chatID string) string {
	content, _ := os.ReadFile(filepath.Join(fake.home, ".kiro", "sessions", "folder", chatID, "session.json"))
	return string(content)
}

func (fake *fakeSandbox) docker() cloud.Docker {
	return cloud.Docker{Run: fake.run, Open: fake.open, Close: func() {
		fake.mutex.Lock()
		defer fake.mutex.Unlock()
		fake.closed++
	}}
}

func (fake *fakeSandbox) record(arguments []string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.commands = append(fake.commands, strings.Join(arguments, " "))
}

func (fake *fakeSandbox) seen() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return strings.Join(fake.commands, "\n")
}

func (fake *fakeSandbox) run(ctx context.Context, input io.Reader, arguments ...string) ([]byte, error) {
	fake.record(arguments)
	if index := slices.Index(arguments, "bash"); index >= 0 && strings.Contains(arguments[index+2], ".kiro\"") {
		command := exec.CommandContext(ctx, "bash", arguments[index+1:]...)
		command.Env = []string{"HOME=" + fake.home, "PATH=" + os.Getenv("PATH")}
		command.Stdin = input
		return command.Output()
	}
	if arguments[0] == "container" {
		return nil, errors.New("Error: No such container")
	}
	return nil, nil
}

func (fake *fakeSandbox) open(_ context.Context, arguments ...string) (*computer.Pipe, error) {
	fake.record(arguments)
	if index := slices.Index(arguments, "python3"); index >= 0 {
		return startPipe(exec.Command("python3", arguments[index+1:]...), nil)
	}
	command := exec.Command(os.Args[0])
	command.Env = append(os.Environ(), fakeAgentVariable+"=1")
	return startPipe(command, func(key string) {
		fake.mutex.Lock()
		defer fake.mutex.Unlock()
		fake.keys = append(fake.keys, key)
	})
}

func startPipe(command *exec.Cmd, onFirstLine func(line string)) (*computer.Pipe, error) {
	input, _ := command.StdinPipe()
	output, _ := command.StdoutPipe()
	if err := command.Start(); err != nil {
		return nil, err
	}
	stop := func() {
		command.Process.Kill()
		command.Wait()
	}
	if onFirstLine == nil {
		return computer.NewPipe(input, output, stop), nil
	}
	reader, writer := io.Pipe()
	go func() {
		lines := bufio.NewReader(reader)
		first, _ := lines.ReadString('\n')
		onFirstLine(strings.TrimSpace(first))
		io.Copy(input, lines)
		input.Close()
	}()
	return computer.NewPipe(writer, output, stop), nil
}

type cloudPool struct {
	pool           *Pool
	sandbox        *fakeSandbox
	events         *collectedEvents
	onCloud        *atomic.Bool
	tools          harness.ToolServer
	sandboxAccount *string
}

func startCloudPool(t *testing.T, credential harness.Credential) cloudPool {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("the relay runs on python3")
	}
	t.Setenv(fakeAgentVariable, "1")
	var visits atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { visits.Add(1) }))
	t.Cleanup(server.Close)
	accounts := &fakeAccounts{placed: credential, usable: map[string]harness.Credential{}}
	if credential.AccountID != "" {
		accounts.usable[credential.AccountID] = credential
	}
	account := "team-01"
	started := cloudPool{sandboxAccount: &account, sandbox: &fakeSandbox{home: t.TempDir()}, events: &collectedEvents{}, onCloud: &atomic.Bool{}, tools: harness.ToolServer{Name: "miko", URL: server.URL + "/mcp"}}
	started.onCloud.Store(true)
	started.sandbox.addChat(t, "fake-session", "first")
	started.pool = NewPool(PoolOptions{
		Agent: Options{Command: os.Args[0], Arguments: []string{}, Logs: &lockedBuffer{}, Listener: started.events.listen,
			ToolServerVisits: func(harness.ToolServer) int { return int(visits.Load()) }},
		DataRoot: t.TempDir(),
		Accounts: accounts.accounts(),
		Cloud: &Cloud{
			ComputerOf: func(context.Context, string) (string, bool) { return "pc-1", started.onCloud.Load() },
			AccountOf:  func(context.Context, string) string { return *started.sandboxAccount },
			Docker:     func(context.Context, string) (cloud.Docker, error) { return started.sandbox.docker(), nil },
			Image:      "miko-computer:test",
			ToolsURL:   server.URL + "/mcp",
		},
	})
	t.Cleanup(func() { started.pool.Close(context.Background()) })
	return started
}

func (started cloudPool) setup() harness.Setup {
	return harness.Setup{Cwd: "/bots/bot1/home", ToolServers: []harness.ToolServer{started.tools}}
}

var teamAccount = harness.Credential{AccountID: "team-01", Key: "key-01"}

func TestABotOnACloudComputerRunsKiroInItsSandbox(t *testing.T) {
	started := startCloudPool(t, teamAccount)

	if err := started.pool.ResumeSession(t.Context(), "team-01@pc-1/fake-session", started.setup()); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if _, err := started.pool.Prompt(t.Context(), "team-01@pc-1/fake-session", harness.Prompt{Text: "hi"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}

	streamed := started.events.ofKind(harness.EventTextDelta)
	if len(streamed) == 0 || streamed[0].HarnessSessionID != "team-01@pc-1/fake-session" {
		t.Fatalf("got %+v", streamed)
	}
	if started.pool.existing(place{accountID: "team-01"}) != nil {
		t.Fatal("kiro also started on the miko server")
	}
}

func TestTheKiroKeyIsSentOnItsInputAndNeverInACommand(t *testing.T) {
	started := startCloudPool(t, teamAccount)

	if err := started.pool.ResumeSession(t.Context(), "team-01@pc-1/fake-session", started.setup()); err != nil {
		t.Fatalf("resume: %v", err)
	}

	if len(started.sandbox.keys) != 1 || started.sandbox.keys[0] != "key-01" {
		t.Fatalf("got keys %v", started.sandbox.keys)
	}
	if strings.Contains(started.sandbox.seen(), "key-01") {
		t.Fatal("the key is in a command")
	}
}

func TestAChatStartsAgainWhenItsBotMovedToOrFromACloudComputer(t *testing.T) {
	started := startCloudPool(t, teamAccount)

	toCloud := started.pool.ResumeSession(t.Context(), "team-01/fake-session", started.setup())
	started.onCloud.Store(false)
	fromCloud := started.pool.ResumeSession(t.Context(), "team-01@pc-1/fake-session", started.setup())

	if !errors.Is(toCloud, errMovedAway) || !errors.Is(fromCloud, errMovedAway) {
		t.Fatalf("got %v and %v", toCloud, fromCloud)
	}
}

func TestWithoutAnAPIKeyKiroStaysOnTheMikoServer(t *testing.T) {
	started := startCloudPool(t, harness.Credential{})
	*started.sandboxAccount = ""

	sessionID, err := started.pool.NewSession(t.Context(), harness.Setup{Cwd: t.TempDir()})

	if err != nil || sessionID != "fake-session" || started.sandbox.seen() != "" {
		t.Fatalf("got %q, %v, %s", sessionID, err, started.sandbox.seen())
	}
}

func TestClosingKiroLetsItsSandboxGo(t *testing.T) {
	started := startCloudPool(t, teamAccount)
	if err := started.pool.ResumeSession(t.Context(), "team-01@pc-1/fake-session", started.setup()); err != nil {
		t.Fatalf("resume: %v", err)
	}

	started.pool.Close(t.Context())

	if started.sandbox.closed != 1 {
		t.Fatalf("closed %d times", started.sandbox.closed)
	}
}

func TestTheModelListLeavesNoKiroRunningWhenTheCloudIsOn(t *testing.T) {
	started := startCloudPool(t, teamAccount)

	catalog := started.pool.Catalog(t.Context())

	if len(catalog.Models) == 0 {
		t.Fatal("no models")
	}
	if started.pool.existing(place{accountID: "team-01"}).isRunning() {
		t.Fatal("kiro still runs on the miko server")
	}
}

const cloudChat = "team-01@pc-1/fake-session"

func TestAChatIsSavedAfterEachMessageAndRestoredInANewSandbox(t *testing.T) {
	started := startCloudPool(t, teamAccount)
	if err := started.pool.ResumeSession(t.Context(), cloudChat, started.setup()); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if _, err := started.pool.Prompt(t.Context(), cloudChat, harness.Prompt{Text: "hi"}); err != nil {
		t.Fatalf("prompt: %v", err)
	}
	started.pool.existing(parsePlace("team-01@pc-1")).Close(t.Context())
	started.sandbox.home = t.TempDir()

	if err := started.pool.ResumeSession(t.Context(), cloudChat, started.setup()); err != nil {
		t.Fatalf("resume in the new sandbox: %v", err)
	}

	if started.sandbox.chat("fake-session") != "first" {
		t.Fatal("the chat was not restored")
	}
}

func TestAChatThatWasNeverSavedIsReportedLostInsteadOfStartingEmpty(t *testing.T) {
	started := startCloudPool(t, teamAccount)

	err := started.pool.ResumeSession(t.Context(), "team-01@pc-1/other-session", started.setup())

	if !errors.Is(err, errChatLost) {
		t.Fatalf("got %v", err)
	}
}

func TestACloudChatIsAsleepUntilKiroRunsInItsSandbox(t *testing.T) {
	started := startCloudPool(t, teamAccount)
	before := started.pool.IsAsleep(cloudChat)
	if err := started.pool.ResumeSession(t.Context(), cloudChat, started.setup()); err != nil {
		t.Fatalf("resume: %v", err)
	}

	if !before || started.pool.IsAsleep(cloudChat) || started.pool.IsAsleep("team-01/fake-session") {
		t.Fatal("expected only the idle cloud chat asleep")
	}
}

func TestABotOnACloudComputerUsesTheSandboxsAccountNotItsOwn(t *testing.T) {
	botAccount := harness.Credential{AccountID: "team-02", Key: "key-02"}
	started := startCloudPool(t, botAccount)
	started.pool.options.Accounts = (&fakeAccounts{placed: botAccount, usable: map[string]harness.Credential{"team-01": teamAccount, "team-02": botAccount}}).accounts()

	sessionID, err := started.pool.NewSession(t.Context(), harness.Setup{Cwd: "/bots/bot1/home"})

	if err != nil || !strings.HasPrefix(sessionID, "team-01@pc-1/") {
		t.Fatalf("got %q, %v", sessionID, err)
	}
	if len(started.sandbox.keys) != 1 || started.sandbox.keys[0] != "key-01" {
		t.Fatalf("kiro got keys %v", started.sandbox.keys)
	}
}

func TestACloudComputerWhoseAccountCannotWorkSaysSoClearly(t *testing.T) {
	botAccount := harness.Credential{AccountID: "team-02", Key: "key-02"}
	started := startCloudPool(t, botAccount)

	_, err := started.pool.NewSession(t.Context(), started.setup())
	resumeErr := started.pool.ResumeSession(t.Context(), cloudChat, started.setup())

	if !errors.Is(err, errComputerAccount) || resumeErr == nil {
		t.Fatalf("got %v and %v", err, resumeErr)
	}
	if started.sandbox.seen() != "" {
		t.Fatal("kiro was started in the sandbox")
	}
}

func TestASandboxOnTheServersOwnLoginKeepsKiroOnTheServer(t *testing.T) {
	started := startCloudPool(t, teamAccount)
	*started.sandboxAccount = ""

	sessionID, err := started.pool.NewSession(t.Context(), harness.Setup{Cwd: t.TempDir()})

	if err != nil || strings.Contains(sessionID, "@") || started.sandbox.seen() != "" {
		t.Fatalf("got %q, %v, %s", sessionID, err, started.sandbox.seen())
	}
}
