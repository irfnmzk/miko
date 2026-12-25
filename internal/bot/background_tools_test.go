package bot

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/background"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type heldProcess struct {
	done   chan struct{}
	finish sync.Once
}

func (process *heldProcess) Output() []byte        { return []byte("ok  api\nPASS\n") }
func (process *heldProcess) Done() <-chan struct{} { return process.done }
func (process *heldProcess) ExitCode() int         { return 0 }
func (process *heldProcess) Kill()                 { process.end() }
func (process *heldProcess) end()                  { process.finish.Do(func() { close(process.done) }) }

type backgroundMachine struct {
	mutex    sync.Mutex
	commands []harness.MachineCommand
	process  *heldProcess
}

func (machine *backgroundMachine) ReadFile(context.Context, string) ([]byte, error) { return nil, nil }
func (machine *backgroundMachine) WriteFile(context.Context, string, io.Reader) error {
	return nil
}
func (machine *backgroundMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.commands = append(machine.commands, command)
	return machine.process, nil
}

type backgroundWake struct {
	sessionID string
	text      string
}

func withBackground(test fixture) (*backgroundMachine, *[]string, chan backgroundWake) {
	machine := &backgroundMachine{process: &heldProcess{done: make(chan struct{})}}
	askedFor := &[]string{}
	wakes := make(chan backgroundWake, 4)
	test.bots.options.Background = background.NewService(background.Options{
		Wake: func(_ context.Context, sessionID string, _ string, text string) {
			wakes <- backgroundWake{sessionID: sessionID, text: text}
		},
	})
	test.bots.options.Machines = func(_ context.Context, agentSessionID string) (harness.Machine, error) {
		*askedFor = append(*askedFor, agentSessionID)
		return machine, nil
	}
	return machine, askedFor, wakes
}

func TestAThreadsBackgroundCommandRunsInTheBotsHomeAndWakesThatThread(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)
	machine, askedFor, wakes := withBackground(test)
	owner := toolOwner{botID: created.ID, threadID: started.ID}

	result, err := callAs(t, test, owner, "run_in_background", map[string]any{"command": "make test", "label": "Tests"})

	if err != nil || !strings.Contains(result.Text, "Started job-1 (Tests)") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
	threadChat, _ := test.store.Session(context.Background(), started.SessionID)
	if len(*askedFor) != 1 || (*askedFor)[0] != threadChat.HarnessSessionID {
		t.Fatalf("expected the thread's machine, got %v", *askedFor)
	}
	if machine.commands[0].Directory != test.bots.WorkingHome(created.ID) {
		t.Fatalf("expected the bot's home, got %q", machine.commands[0].Directory)
	}
	machine.process.end()
	select {
	case got := <-wakes:
		if got.sessionID != started.SessionID || !strings.Contains(got.text, "PASS") {
			t.Fatalf("expected the thread woken with the output, got %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected a wake")
	}
}

func TestStartingABackgroundCommandTellsTheBotNotToWaitForAServer(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	withBackground(test)

	result, err := callAs(t, test, toolOwner{botID: created.ID}, "run_in_background", map[string]any{"command": "npm run dev"})

	if err != nil || !strings.Contains(result.Text, "server or watcher, do not end your turn to wait for it") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
}

func TestTheBotListsReadsAndKillsItsBackgroundCommands(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	machine, _, wakes := withBackground(test)
	owner := toolOwner{botID: created.ID}
	callAs(t, test, owner, "run_in_background", map[string]any{"command": "make test"})

	listed, _ := callAs(t, test, owner, "list_background", map[string]any{})
	read, _ := callAs(t, test, owner, "read_background", map[string]any{"job": "job-1", "lines": 1})
	killed, killErr := callAs(t, test, owner, "kill_background", map[string]any{"job": "job-1"})

	if !strings.Contains(listed.Text, "job-1 · make test") || !strings.Contains(listed.Text, "running") {
		t.Fatalf("list got %q", listed.Text)
	}
	if !strings.Contains(read.Text, "PASS") || strings.Contains(read.Text, "ok  api") {
		t.Fatalf("expected only the last line, got %q", read.Text)
	}
	if killErr != nil || !strings.Contains(killed.Text, "killed") {
		t.Fatalf("kill got %q, %v", killed.Text, killErr)
	}
	select {
	case <-machine.process.done:
	default:
		t.Fatal("expected the command stopped")
	}
	select {
	case got := <-wakes:
		t.Fatalf("expected no wake after a kill, got %+v", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestArchivingABotStopsItsBackgroundCommands(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	machine, _, _ := withBackground(test)
	callAs(t, test, toolOwner{botID: created.ID}, "run_in_background", map[string]any{"command": "sleep 600"})

	if err := test.bots.Archive(context.Background(), created.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}

	select {
	case <-machine.process.done:
	case <-time.After(time.Second):
		t.Fatal("expected the command stopped")
	}
}

func TestStartingAServerWithReadyTextTellsTheBotToGoOn(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	withBackground(test)

	result, err := callAs(t, test, toolOwner{botID: created.ID}, "run_in_background", map[string]any{"command": "npm run dev", "ready_text": "PASS"})

	if err != nil || !strings.Contains(result.Text, "is ready. It keeps running") || !strings.Contains(result.Text, "ok  api") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
}

func TestAReadyWaitWithoutAPortOrTextIsRefused(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	machine, _, _ := withBackground(test)

	_, err := callAs(t, test, toolOwner{botID: created.ID}, "run_in_background", map[string]any{"command": "npm run dev", "ready_seconds": 20})

	if err == nil || len(machine.commands) != 0 {
		t.Fatalf("expected the call refused before anything started, got %v", err)
	}
}

func TestReadingWithReadyTextWaitsForAServerMikoMovedToTheBackground(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	machine, _, _ := withBackground(test)
	chat := test.bots.botSession(context.Background(), storedBot(t, test, created.ID))
	job := test.bots.options.Background.Adopt(created.ID, chat, "", "npm run dev", machine.process)

	result, err := callAs(t, test, toolOwner{botID: created.ID}, "read_background", map[string]any{"job": job.ID, "ready_text": "PASS"})

	if err != nil || !strings.Contains(result.Text, "is ready. It keeps running") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
}

func storedBot(t *testing.T, test fixture, botID string) store.Bot {
	t.Helper()
	record, err := test.store.Bot(context.Background(), botID)
	if err != nil {
		t.Fatalf("read bot: %v", err)
	}
	return record
}
