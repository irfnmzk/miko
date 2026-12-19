package miko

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
}

func (machine *slowMachine) ReadFile(context.Context, string) ([]byte, error) { return nil, nil }
func (machine *slowMachine) WriteFile(context.Context, string, io.Reader) error {
	return nil
}
func (machine *slowMachine) Start(context.Context, harness.MachineCommand) (harness.MachineProcess, error) {
	return machine.process, nil
}

func TestASteerMovesARunningBashCommandToTheBackground(t *testing.T) {
	state := newSessionState("session-1", harness.Setup{})
	machine := &slowMachine{process: &runningProcess{done: make(chan struct{})}}
	handedOver := make(chan string, 1)
	place := workspace{machine: machine, cwd: "/home/bot", steered: state.steeredSignal, background: func(line string, process harness.MachineProcess) (string, error) {
		handedOver <- line
		return "job-4", nil
	}}
	finished := make(chan toolOutcome, 1)
	go func() { finished <- runBash(context.Background(), place, json.RawMessage(`{"command":"make test"}`)) }()
	time.Sleep(20 * time.Millisecond)

	state.addSteer("are you done?")

	select {
	case outcome := <-finished:
		if outcome.failed || !containsAll(outcome.text, "still compiling", "background as job-4") {
			t.Fatalf("unexpected outcome: %+v", outcome)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected bash to return when the user steered")
	}
	if line := <-handedOver; line != "make test" {
		t.Fatalf("expected make test handed over, got %q", line)
	}
}

func TestASteerSentBeforeTheCommandStartedDoesNotMoveIt(t *testing.T) {
	state := newSessionState("session-1", harness.Setup{})
	state.addSteer("also check the docs")
	process := &runningProcess{done: make(chan struct{})}
	place := workspace{machine: &slowMachine{process: process}, cwd: "/home/bot", steered: state.steeredSignal, background: func(string, harness.MachineProcess) (string, error) {
		t.Error("expected nothing moved")
		return "", nil
	}}
	finished := make(chan toolOutcome, 1)
	go func() { finished <- runBash(context.Background(), place, json.RawMessage(`{"command":"ls"}`)) }()
	time.Sleep(20 * time.Millisecond)

	close(process.done)
	outcome := <-finished

	if strings.Contains(outcome.text, "background") {
		t.Fatalf("expected a plain result, got %q", outcome.text)
	}
}

func TestABashCommandRunningPastTheForegroundLimitMovesToTheBackground(t *testing.T) {
	state := newSessionState("session-1", harness.Setup{})
	place := workspace{
		machine: &slowMachine{process: &runningProcess{done: make(chan struct{})}}, cwd: "/home/bot",
		steered: state.steeredSignal, foreground: 20 * time.Millisecond,
		background: func(string, harness.MachineProcess) (string, error) { return "job-9", nil },
	}

	outcome := runBash(context.Background(), place, json.RawMessage(`{"command":"go build ./..."}`))

	if outcome.failed || !containsAll(outcome.text, "ran longer than a minute", "background as job-9") {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}
