package bot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type memoryMachine struct {
	mutex    sync.Mutex
	files    map[string]string
	commands []string
	offline  bool
}

func (machine *memoryMachine) reach(context.Context, string) error {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	if machine.offline {
		return fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("Can't reach the computer at laptop.local"))
	}
	return nil
}

func (machine *memoryMachine) ReadFile(_ context.Context, path string) ([]byte, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	if machine.offline {
		return nil, errors.New("computer offline")
	}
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
	botHarness := &fakeHarness{}
	machine := &memoryMachine{files: map[string]string{}}
	sessions := session.NewService(session.Options{
		Store: database, Harnesses: []harness.Harness{botHarness}, BotMachine: func(string) harness.Machine { return machine },
		Publisher: nopPublisher{},
	})
	botHarness.listener = sessions.HandleHarnessEvent
	bots := NewService(Options{Store: database, Sessions: sessions, Publisher: nopPublisher{}, Root: filepath.Join(directory, "bots"), ToolsURL: "http://127.0.0.1:7420/mcp", Machine: machine, Reach: machine.reach})
	sessions.SetHooks(bots)
	return computerFixture{fixture: fixture{bots: bots, sessions: sessions, harness: botHarness, store: database}, botHarness: botHarness, machine: machine}
}

func TestABotFromBeforeTheUpdateHasItsSoulUserAndMemoryImportedOnce(t *testing.T) {
	test := newComputerFixture(t)
	botID := "0123456789abcdef01234567"
	home := test.bots.homeOf(botID)
	chat, err := test.sessions.CreateBotChat(context.Background(), home, "Old bot", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}
	if err := test.store.CreateBot(context.Background(), store.Bot{ID: botID, Name: "Old bot", SessionID: chat.ID}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	test.machine.WriteFile(context.Background(), filepath.Join(home, "SOUL.md"), strings.NewReader("Calm and brief."))
	test.machine.WriteFile(context.Background(), filepath.Join(home, "MEMORY.md"), strings.NewReader("- likes tea\n"))

	memory, _ := test.bots.Memory(context.Background(), botID)
	test.machine.WriteFile(context.Background(), filepath.Join(home, "MEMORY.md"), strings.NewReader("- changed on disk\n"))
	again, _ := test.bots.Memory(context.Background(), botID)

	if memory.Text != "- likes tea\n" || again.Text != memory.Text {
		t.Fatalf("expected the file imported once, got %q then %q", memory.Text, again.Text)
	}
	if soul := test.bots.soulSection(context.Background(), botID); !strings.Contains(soul, "Calm and brief.") {
		t.Fatalf("expected the imported soul, got %q", soul)
	}
}

func TestAnUnreachableComputerDelaysTheImport(t *testing.T) {
	test := newComputerFixture(t)
	botID := "0123456789abcdef01234568"
	home := test.bots.homeOf(botID)
	chat, _ := test.sessions.CreateBotChat(context.Background(), home, "Old bot", api.SelectionRequest{})
	test.store.CreateBot(context.Background(), store.Bot{ID: botID, Name: "Old bot", SessionID: chat.ID})
	test.machine.WriteFile(context.Background(), filepath.Join(home, "MEMORY.md"), strings.NewReader("- likes tea\n"))
	test.machine.setOffline(true)

	offline, _ := test.bots.Memory(context.Background(), botID)
	test.machine.setOffline(false)
	online, _ := test.bots.Memory(context.Background(), botID)

	if offline.Text != "" || online.Text != "- likes tea\n" {
		t.Fatalf("expected the import to wait for the computer, got %q then %q", offline.Text, online.Text)
	}
}

func TestANewBotHasNothingToImportFromItsComputer(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)

	imported, err := test.store.IdentityImported(context.Background(), created.ID)

	if err != nil || !imported {
		t.Fatalf("expected a new bot to need no import, got %v, %v", imported, err)
	}
}

func TestABotWhoseComputerIsOfflineStillAnswersAndIsToldWhy(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)
	test.machine.setOffline(true)
	test.bots.mutex.Lock()
	delete(test.bots.injected, created.ID)
	test.bots.mutex.Unlock()

	test.sessions.SendMessage(context.Background(), created.SessionID, api.SendMessageRequest{Text: "hello"})
	waitIdle(t, test.fixture, created.SessionID)

	prompt := test.botHarness.lastPrompt()
	if !strings.Contains(prompt, "Your computer is offline (Can't reach the computer at laptop.local)") || !strings.Contains(prompt, "Your skills: unavailable this turn") {
		t.Fatalf("expected the offline line in the prompt, got:\n%s", prompt)
	}
	listed := items(t, test.fixture, created.SessionID)
	if last := listed[len(listed)-1]; last.Kind != api.ItemMessage || last.Role != "assistant" {
		t.Fatalf("expected the bot to answer, got %+v", last)
	}
}

func (machine *memoryMachine) setOffline(offline bool) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.offline = offline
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

func TestAThreadsPagesAreReadFromItsOwnFolderFirst(t *testing.T) {
	test := newComputerFixture(t)
	created := createBot(t, test.fixture)
	chat, _ := test.store.Session(context.Background(), created.SessionID)
	run, err := test.sessions.CreateRunSession(context.Background(), chat, "Report")
	if err != nil {
		t.Fatalf("create run session: %v", err)
	}
	threadFolder := filepath.Join(test.bots.homeOf(created.ID), "threads", "t1")
	test.sessions.SetWorkFolder(func(_ context.Context, record store.Session) string {
		if record.ID == run.ID {
			return threadFolder
		}
		return ""
	})
	test.machine.WriteFile(context.Background(), filepath.Join(threadFolder, "report.md"), strings.NewReader("# Report"))
	test.machine.WriteFile(context.Background(), filepath.Join(test.bots.homeOf(created.ID), "notes.md"), strings.NewReader("# Notes"))

	page, _, err := test.sessions.ReadBotFile(context.Background(), run.ID, "report.md")
	home, _, homeErr := test.sessions.ReadBotFile(context.Background(), run.ID, "notes.md")

	if err != nil || string(page.Content) != "# Report" {
		t.Fatalf("expected the thread's page, got %q, %v", page.Content, err)
	}
	if homeErr != nil || string(home.Content) != "# Notes" {
		t.Fatalf("expected the home file as a fallback, got %q, %v", home.Content, homeErr)
	}
}
