package kiro

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

type movedCommand struct {
	sessionID string
	line      string
	process   harness.MachineProcess
}

func startKiroThatMovesCommands(t *testing.T, machine *fakeMachine) (*Kiro, chan movedCommand) {
	t.Helper()
	return startKiroWithForegroundLimit(t, machine, 0)
}

func startKiroWithForegroundLimit(t *testing.T, machine *fakeMachine, limit time.Duration) (*Kiro, chan movedCommand) {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	moved := make(chan movedCommand, 4)
	background := func(_ context.Context, sessionID string, line string, process harness.MachineProcess) (string, error) {
		moved <- movedCommand{sessionID: sessionID, line: line, process: process}
		return "job-7", nil
	}
	kiro := New(Options{Command: os.Args[0], Arguments: []string{}, Logs: &lockedBuffer{}, Machines: machineFinder(machine), Background: background, Foreground: limit})
	t.Cleanup(func() { kiro.Close(context.Background()) })
	return kiro, moved
}

func createTerminal(t *testing.T, kiro *Kiro, sessionID string, command string) string {
	t.Helper()
	created := request(t, kiro, acp.MethodTerminalCreate, acp.CreateTerminalParams{SessionID: sessionID, Command: command})
	var terminal acp.CreateTerminalResult
	json.Unmarshal(created, &terminal)
	return terminal.TerminalID
}

func TestSteeringMovesARunningCommandToTheBackgroundAndEndsItsWait(t *testing.T) {
	machine := newFakeMachine()
	kiro, moved := startKiroThatMovesCommands(t, machine)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})
	terminalID := createTerminal(t, kiro, sessionID, "make test")
	waited := make(chan json.RawMessage, 1)
	go func() { waited <- request(t, kiro, acp.MethodTerminalWait, acp.TerminalParams{TerminalID: terminalID}) }()

	if err := kiro.Steer(ctx, sessionID, "what is taking so long?"); err != nil {
		t.Fatalf("steer: %v", err)
	}

	select {
	case reply := <-waited:
		if string(reply) != `{"exitCode":0,"signal":null}` {
			t.Fatalf("expected the wait to end at once, got %s", reply)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected the wait to end when the user steered")
	}
	got := <-moved
	if got.sessionID != sessionID || got.line != "make test" || got.process != machine.processes[0] {
		t.Fatalf("expected the running command handed over, got %+v", got)
	}
	output := request(t, kiro, acp.MethodTerminalOutput, acp.TerminalParams{TerminalID: terminalID})
	if !strings.Contains(string(output), "output of make test") || !strings.Contains(string(output), "background as job-7") {
		t.Fatalf("expected the output and the note, got %s", output)
	}
}

func TestAMovedCommandSurvivesReleaseKillAndStop(t *testing.T) {
	machine := newFakeMachine()
	kiro, moved := startKiroThatMovesCommands(t, machine)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})
	terminalID := createTerminal(t, kiro, sessionID, "make test")
	kiro.Steer(ctx, sessionID, "one more thing")
	<-moved

	request(t, kiro, acp.MethodTerminalKill, acp.TerminalParams{TerminalID: terminalID})
	request(t, kiro, acp.MethodTerminalRelease, acp.TerminalParams{TerminalID: terminalID})
	kiro.Cancel(sessionID)

	if machine.processes[0].killed {
		t.Fatal("expected the moved command to keep running")
	}
}

func TestSteeringLeavesEndedCommandsAndOtherSessionsAlone(t *testing.T) {
	machine := newFakeMachine()
	kiro, moved := startKiroThatMovesCommands(t, machine)
	ctx := context.Background()
	sessionID, _ := kiro.NewSession(ctx, harness.Setup{Cwd: t.TempDir()})
	createTerminal(t, kiro, sessionID, "ls")
	createTerminal(t, kiro, "another-session", "make build")
	machine.processes[0].exit(0)

	kiro.Steer(ctx, sessionID, "never mind")

	select {
	case got := <-moved:
		t.Fatalf("expected nothing moved, got %+v", got)
	default:
	}
	kiro.Cancel("another-session")
	if !machine.processes[1].killed {
		t.Fatal("expected the other session's command still in the foreground")
	}
}

func TestACommandRunningPastTheForegroundLimitMovesToTheBackgroundOnItsOwn(t *testing.T) {
	machine := newFakeMachine()
	kiro, moved := startKiroWithForegroundLimit(t, machine, 20*time.Millisecond)
	terminalID := createTerminal(t, kiro, "session-1", "pnpm install")

	waited := request(t, kiro, acp.MethodTerminalWait, acp.TerminalParams{TerminalID: terminalID})

	if string(waited) != `{"exitCode":0,"signal":null}` {
		t.Fatalf("expected the wait to end once the limit passed, got %s", waited)
	}
	if got := <-moved; got.line != "pnpm install" {
		t.Fatalf("expected pnpm install moved, got %+v", got)
	}
	output := request(t, kiro, acp.MethodTerminalOutput, acp.TerminalParams{TerminalID: terminalID})
	if !strings.Contains(string(output), "ran longer than a minute") {
		t.Fatalf("expected the note to say why, got %s", output)
	}
}

func TestAQuickCommandStaysInTheForeground(t *testing.T) {
	machine := newFakeMachine()
	kiro, moved := startKiroWithForegroundLimit(t, machine, 50*time.Millisecond)
	createTerminal(t, kiro, "session-1", "ls")
	machine.processes[0].exit(0)

	select {
	case got := <-moved:
		t.Fatalf("expected nothing moved, got %+v", got)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestACommandStartsWithTheBackgroundLimitSoAMovedServerKeepsRunning(t *testing.T) {
	machine := newFakeMachine()
	kiro, _ := startKiroThatMovesCommands(t, machine)
	sessionID, _ := kiro.NewSession(context.Background(), harness.Setup{Cwd: t.TempDir()})

	createTerminal(t, kiro, sessionID, "npm run dev")

	if got := machine.commands[0].Timeout; got != harness.BackgroundLimit {
		t.Fatalf("expected the background limit, got %s", got)
	}
}
