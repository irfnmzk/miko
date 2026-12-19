package background

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

type fakeProcess struct {
	output   string
	exitCode int
	done     chan struct{}
	finish   sync.Once
	killed   bool
}

func newFakeProcess(output string) *fakeProcess {
	return &fakeProcess{output: output, done: make(chan struct{})}
}

func (process *fakeProcess) Output() []byte        { return []byte(process.output) }
func (process *fakeProcess) Done() <-chan struct{} { return process.done }
func (process *fakeProcess) ExitCode() int         { return process.exitCode }
func (process *fakeProcess) Kill() {
	process.finish.Do(func() {
		process.killed = true
		process.exitCode = 137
		close(process.done)
	})
}
func (process *fakeProcess) exit(code int) {
	process.finish.Do(func() {
		process.exitCode = code
		close(process.done)
	})
}

type fakeMachine struct {
	commands []harness.MachineCommand
	process  *fakeProcess
}

func (machine *fakeMachine) ReadFile(context.Context, string) ([]byte, error) { return nil, nil }
func (machine *fakeMachine) WriteFile(context.Context, string, io.Reader) error {
	return nil
}
func (machine *fakeMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.commands = append(machine.commands, command)
	return machine.process, nil
}

type wake struct {
	sessionID string
	trigger   string
	text      string
}

type fixture struct {
	service *Service
	wakes   chan wake
	clock   time.Time
}

func newFixture() *fixture {
	test := &fixture{wakes: make(chan wake, 20), clock: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)}
	test.service = NewService(Options{
		Now: func() time.Time { return test.clock },
		Wake: func(_ context.Context, sessionID string, trigger string, text string) {
			test.wakes <- wake{sessionID: sessionID, trigger: trigger, text: text}
		},
	})
	return test
}

func (test *fixture) nextWake(t *testing.T) wake {
	t.Helper()
	select {
	case got := <-test.wakes:
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("expected a wake")
		return wake{}
	}
}

func (test *fixture) waitUntilEnded(t *testing.T, botID string, jobID string) Job {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		for _, job := range test.service.List(botID) {
			if job.ID == jobID && !job.Running {
				return job
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("expected %s to end", jobID)
	return Job{}
}

func TestAnEndedCommandWakesTheChatThatStartedItWithItsLastLines(t *testing.T) {
	test := newFixture()
	process := newFakeProcess("compiling\nok  api 3.2s\nPASS\n")
	job := test.service.Adopt("bot-1", "thread-chat", "API tests", "make test", process)

	test.clock = test.clock.Add(4*time.Minute + 12*time.Second)
	process.exit(0)
	got := test.nextWake(t)

	if got.sessionID != "thread-chat" || got.trigger != Trigger {
		t.Fatalf("expected the starting chat woken with the background trigger, got %+v", got)
	}
	for _, want := range []string{job.ID, "API tests", "exit code 0", "4m12s", "PASS"} {
		if !strings.Contains(got.text, want) {
			t.Fatalf("expected %q in the wake, got %q", want, got.text)
		}
	}
}

func TestACommandTheBotKilledWakesNobody(t *testing.T) {
	test := newFixture()
	process := newFakeProcess("")
	job := test.service.Adopt("bot-1", "main-chat", "", "sleep 600", process)

	killed, err := test.service.Kill("bot-1", job.ID)

	if err != nil || !process.killed || !killed.Killed || killed.Running {
		t.Fatalf("expected the command killed and ended, got %+v, %v", killed, err)
	}
	select {
	case got := <-test.wakes:
		t.Fatalf("expected no wake for a killed command, got %+v", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestAnotherBotCanNeitherReadNorKillACommand(t *testing.T) {
	test := newFixture()
	process := newFakeProcess("secret output")
	job := test.service.Adopt("bot-1", "main-chat", "", "make", process)

	_, _, readErr := test.service.Output("bot-2", job.ID, 10)
	_, killErr := test.service.Kill("bot-2", job.ID)

	if !errors.Is(readErr, ErrUnknownJob) || !errors.Is(killErr, ErrUnknownJob) || process.killed {
		t.Fatalf("expected the other bot refused, got %v and %v", readErr, killErr)
	}
	if len(test.service.List("bot-2")) != 0 {
		t.Fatal("expected the other bot to list nothing")
	}
}

func TestStartingACommandGivesItTheBackgroundTimeLimit(t *testing.T) {
	test := newFixture()
	machine := &fakeMachine{process: newFakeProcess("")}

	job, err := test.service.Start(context.Background(), StartRequest{
		BotID: "bot-1", SessionID: "main-chat", Machine: machine,
		Command: harness.MachineCommand{Line: "go test ./...", Directory: "/home/miko/bots/bot-1/home"},
	})

	if err != nil || !job.Running || job.Label != "go test ./..." {
		t.Fatalf("expected a running job labelled with its command, got %+v, %v", job, err)
	}
	if machine.commands[0].Timeout != Timeout || machine.commands[0].Directory != "/home/miko/bots/bot-1/home" {
		t.Fatalf("expected the background time limit in the bot's folder, got %+v", machine.commands[0])
	}
}

func TestAnEmptyCommandIsRefused(t *testing.T) {
	test := newFixture()

	_, err := test.service.Start(context.Background(), StartRequest{BotID: "bot-1", Machine: &fakeMachine{}, Command: harness.MachineCommand{Line: "  "}})

	if err == nil {
		t.Fatal("expected an empty command refused")
	}
}

func TestReadingShowsOnlyTheLastLines(t *testing.T) {
	test := newFixture()
	job := test.service.Adopt("bot-1", "main-chat", "", "make", newFakeProcess("one\ntwo\nthree\nfour\n"))

	_, output, err := test.service.Output("bot-1", job.ID, 2)

	if err != nil || output != "three\nfour" {
		t.Fatalf("expected the last two lines, got %q, %v", output, err)
	}
}

func TestOnlyTheTenNewestEndedCommandsOfABotAreKept(t *testing.T) {
	test := newFixture()
	var first Job
	for index := range 12 {
		process := newFakeProcess("")
		job := test.service.Adopt("bot-1", "main-chat", "", "true", process)
		if index == 0 {
			first = job
		}
		test.clock = test.clock.Add(time.Second)
		process.exit(0)
		test.waitUntilEnded(t, "bot-1", job.ID)
	}

	jobs := test.service.List("bot-1")

	if len(jobs) != keptEndedPerBot {
		t.Fatalf("expected %d kept, got %d", keptEndedPerBot, len(jobs))
	}
	if _, _, err := test.service.Output("bot-1", first.ID, 5); !errors.Is(err, ErrUnknownJob) {
		t.Fatalf("expected the oldest forgotten, got %v", err)
	}
}

func TestKillingEveryCommandOfABotLeavesOtherBotsAlone(t *testing.T) {
	test := newFixture()
	mine := newFakeProcess("")
	theirs := newFakeProcess("")
	test.service.Adopt("bot-1", "main-chat", "", "sleep 600", mine)
	test.service.Adopt("bot-2", "other-chat", "", "sleep 600", theirs)

	test.service.KillAllOf("bot-1")

	if !mine.killed || theirs.killed {
		t.Fatalf("expected only bot-1's command killed, got %v and %v", mine.killed, theirs.killed)
	}
}

func TestAUserStopWakesTheChatSayingTheUserStoppedIt(t *testing.T) {
	test := newFixture()
	process := newFakeProcess("half done\n")
	job := test.service.Adopt("bot-1", "main-chat", "Deploy", "make deploy", process)

	stopped, err := test.service.StopForUser("main-chat", job.ID)
	got := test.nextWake(t)

	if err != nil || !process.killed || stopped.StoppedBy != stoppedByUser {
		t.Fatalf("expected the user's stop, got %+v, %v", stopped, err)
	}
	if got.sessionID != "main-chat" || !strings.Contains(got.text, "The user stopped your background command "+job.ID) {
		t.Fatalf("expected the chat told the user stopped it, got %+v", got)
	}
}

func TestTheUserStopsOnlyCommandsOfTheChatTheyAreIn(t *testing.T) {
	test := newFixture()
	process := newFakeProcess("")
	job := test.service.Adopt("bot-1", "thread-chat", "", "make", process)

	_, err := test.service.StopForUser("main-chat", job.ID)

	if !errors.Is(err, ErrUnknownJob) || process.killed {
		t.Fatalf("expected a stop from another chat refused, got %v", err)
	}
}

func TestAChatListsOnlyItsRunningCommandsAndHearsEachChange(t *testing.T) {
	changes := make(chan string, 10)
	service := NewService(Options{Changed: func(sessionID string) { changes <- sessionID }})
	ended := newFakeProcess("")
	service.Adopt("bot-1", "main-chat", "", "make build", ended)
	service.Adopt("bot-1", "main-chat", "", "make test", newFakeProcess(""))
	service.Adopt("bot-1", "thread-chat", "", "make lint", newFakeProcess(""))

	ended.exit(0)
	for range 4 {
		select {
		case <-changes:
		case <-time.After(2 * time.Second):
			t.Fatal("expected a change for every start and end")
		}
	}

	running := service.RunningIn("main-chat")
	if len(running) != 1 || running[0].Line != "make test" {
		t.Fatalf("expected only make test running in the main chat, got %+v", running)
	}
}
