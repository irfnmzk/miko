package machinetools

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

type runningProcess struct {
	done chan struct{}
}

func (process *runningProcess) Output() []byte        { return []byte("still compiling\n") }
func (process *runningProcess) Done() <-chan struct{} { return process.done }
func (process *runningProcess) ExitCode() int         { return 0 }
func (process *runningProcess) Kill()                 {}

type slowMachine struct {
	process *runningProcess
	command harness.MachineCommand
}

func (machine *slowMachine) ReadFile(context.Context, string) ([]byte, error) { return nil, nil }
func (machine *slowMachine) WriteFile(context.Context, string, io.Reader) error {
	return nil
}
func (machine *slowMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.command = command
	return machine.process, nil
}

func TestASteerMovesARunningBashCommandToTheBackground(t *testing.T) {
	signal := &steerSignal{}
	machine := &slowMachine{process: &runningProcess{done: make(chan struct{})}}
	handedOver := make(chan string, 1)
	place := Place{Machine: machine, Cwd: "/home/bot", Steered: signal.next, Background: func(line string, process harness.MachineProcess) (string, error) {
		handedOver <- line
		return "job-4", nil
	}}
	finished := make(chan Outcome, 1)
	go func() { finished <- runBash(context.Background(), place, json.RawMessage(`{"command":"make test"}`)) }()
	time.Sleep(20 * time.Millisecond)

	signal.steer()

	select {
	case outcome := <-finished:
		if outcome.Failed || !containsAll(outcome.Text, "still compiling", "background as job-4") {
			t.Fatalf("unexpected outcome: %+v", outcome)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected bash to return when the user steered")
	}
	if line := <-handedOver; line != "make test" {
		t.Fatalf("expected make test handed over, got %q", line)
	}
	if machine.command.Timeout != harness.BackgroundLimit {
		t.Fatalf("expected a moved command to keep the background limit, got %s", machine.command.Timeout)
	}
}

func TestASteerSentBeforeTheCommandStartedDoesNotMoveIt(t *testing.T) {
	signal := &steerSignal{}
	signal.steer()
	process := &runningProcess{done: make(chan struct{})}
	place := Place{Machine: &slowMachine{process: process}, Cwd: "/home/bot", Steered: signal.next, Background: func(string, harness.MachineProcess) (string, error) {
		t.Error("expected nothing moved")
		return "", nil
	}}
	finished := make(chan Outcome, 1)
	go func() { finished <- runBash(context.Background(), place, json.RawMessage(`{"command":"ls"}`)) }()
	time.Sleep(20 * time.Millisecond)

	close(process.done)
	outcome := <-finished

	if strings.Contains(outcome.Text, "background") {
		t.Fatalf("expected a plain result, got %q", outcome.Text)
	}
}

func TestABashCommandRunningPastTheForegroundLimitMovesToTheBackground(t *testing.T) {
	signal := &steerSignal{}
	place := Place{
		Machine: &slowMachine{process: &runningProcess{done: make(chan struct{})}}, Cwd: "/home/bot",
		Steered: signal.next, Foreground: 20 * time.Millisecond,
		Background: func(string, harness.MachineProcess) (string, error) { return "job-9", nil },
	}

	outcome := runBash(context.Background(), place, json.RawMessage(`{"command":"go build ./..."}`))

	if outcome.Failed || !containsAll(outcome.Text, "ran longer than a minute", "background as job-9") {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}
