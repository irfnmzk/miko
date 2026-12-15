package bot

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type memoryMachine struct {
	mutex    sync.Mutex
	files    map[string]string
	commands []string
}

func (machine *memoryMachine) Ensure(context.Context) error { return nil }

func (machine *memoryMachine) ReadFile(_ context.Context, path string) ([]byte, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	content, found := machine.files[path]
	if !found {
		return nil, harness.ErrFileNotFound
	}
	return []byte(content), nil
}

func (machine *memoryMachine) WriteFile(_ context.Context, path string, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.files[path] = string(data)
	return nil
}

func (machine *memoryMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.commands = append(machine.commands, command.Line)
	return doneProcess{}, nil
}

type doneProcess struct{}

func (doneProcess) Output() []byte { return nil }

func (doneProcess) Done() <-chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func (doneProcess) ExitCode() int { return 0 }

func (doneProcess) Kill() {}

func (machine *memoryMachine) ranCommand(fragment string) bool {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	for _, line := range machine.commands {
		if strings.Contains(line, fragment) {
			return true
		}
	}
	return false
}

type computerFixture struct {
	fixture
	botHarness *fakeHarness
	machine    *memoryMachine
}

func newComputerFixture(t *testing.T) computerFixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	sessionHarness := &fakeHarness{}
	botHarness := &fakeHarness{}
	machine := &memoryMachine{files: map[string]string{}}
	sessions := session.NewService(session.Options{
		Store: database, Harnesses: []harness.Harness{sessionHarness}, BotHarness: botHarness, BotMachine: machine,
		Publisher: nopPublisher{},
	})
	sessionHarness.listener = sessions.HandleHarnessEvent
	botHarness.listener = sessions.HandleHarnessEvent
	bots := NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Root: filepath.Join(directory, "bots"), ToolsURL: "http://127.0.0.1:7420/mcp", Machine: machine})
	sessions.SetHooks(bots)
	return computerFixture{fixture: fixture{bots: bots, sessions: sessions, harness: sessionHarness, store: database}, botHarness: botHarness, machine: machine}
}

func TestABotOnAComputerTalksToTheBotHarnessOnly(t *testing.T) {
	test := newComputerFixture(t)

	createBot(t, test.fixture)

	if len(test.botHarness.prompts) != 1 || len(test.harness.prompts) != 0 {
		t.Fatalf("expected the greeting on the bot harness only, got bot %d and session %d prompts", len(test.botHarness.prompts), len(test.harness.prompts))
	}
}

func TestABotOnAComputerKeepsItsMemoryThere(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)
	memoryPath := filepath.Join(test.bots.homeOf(created.ID), "MEMORY.md")
	test.machine.WriteFile(context.Background(), memoryPath, strings.NewReader("- likes tea\n"))

	test.sessions.SendMessage(context.Background(), created.SessionID, api.SendMessageRequest{Text: "hello again"})
	waitIdle(t, test.fixture, created.SessionID)

	if _, err := os.Stat(memoryPath); !os.IsNotExist(err) {
		t.Fatalf("expected no memory file on the host, got %v", err)
	}
	memory, _ := test.bots.Memory(context.Background(), created.ID)
	if memory.Text != "- likes tea\n" {
		t.Fatalf("expected the memory from the computer, got %q", memory.Text)
	}
}

func TestABotsPagesAreReadFromItsComputer(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)
	pagePath := filepath.Join(test.bots.homeOf(created.ID), "charts", "sales.html")
	test.machine.WriteFile(context.Background(), pagePath, strings.NewReader("<h1>Sales</h1>"))
	test.machine.WriteFile(context.Background(), "/etc/passwd", strings.NewReader("root:x:0:0"))

	page, isBot, err := test.sessions.ReadBotFile(context.Background(), created.SessionID, "charts/sales.html")
	_, _, escapeErr := test.sessions.ReadBotFile(context.Background(), created.SessionID, "../../../etc/passwd")

	if err != nil || !isBot || page.Name != "sales.html" || string(page.Content) != "<h1>Sales</h1>" {
		t.Fatalf("expected the page from the computer, got %+v %v %v", page, isBot, err)
	}
	if escapeErr == nil {
		t.Fatal("expected a path climbing out of the bot folder to stay inside it")
	}
}

func TestABotKeepsOneScreenTokenAndUnknownBotsGetNone(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)

	first, err := test.bots.ScreenToken(context.Background(), created.ID)
	second, _ := test.bots.ScreenToken(context.Background(), created.ID)
	_, unknownErr := test.bots.ScreenToken(context.Background(), "nobody")

	if err != nil || first == "" || first != second {
		t.Fatalf("expected one stable token, got %q and %q (%v)", first, second, err)
	}
	if unknownErr == nil {
		t.Fatal("expected an unknown bot to get no screen")
	}
}
