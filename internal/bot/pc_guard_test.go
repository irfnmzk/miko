package bot

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

type recordingMachine struct {
	started []string
}

func (machine *recordingMachine) ReadFile(context.Context, string) ([]byte, error) { return nil, nil }

func (machine *recordingMachine) WriteFile(context.Context, string, io.Reader) error { return nil }

func (machine *recordingMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.started = append(machine.started, command.Line)
	return nil, nil
}

func TestAnEverydayCommandOnAPCRunsRightAway(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}

	if _, err := guard.Start(context.Background(), harness.MachineCommand{Line: "ls -la"}); err != nil {
		t.Fatalf("start: %v", err)
	}
	if len(machine.started) != 1 {
		t.Fatalf("started = %v", machine.started)
	}
}

func TestARiskyCommandOnAPCWaitsForTheUsersApproval(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}

	_, err := guard.Start(context.Background(), harness.MachineCommand{Line: "sudo apt install ffmpeg", Directory: "/tmp"})

	if err == nil || !strings.Contains(err.Error(), "needs their approval") {
		t.Fatalf("err = %v", err)
	}
	if len(machine.started) != 0 {
		t.Fatalf("a risky command ran: %v", machine.started)
	}
	found := false
	for _, item := range items(t, test, created.SessionID) {
		if item.Kind == api.ItemApproval && strings.Contains(item.Text, "Run on your PC: sudo apt install ffmpeg") {
			found = true
		}
	}
	if !found {
		t.Fatal("no approval card for the risky command")
	}
}

func TestARiskyCommandRunsWhenRetriedAfterTheUserAnsweredItsCardInWriting(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}
	install := harness.MachineCommand{Line: "winget install Rustlang.Rustup", Directory: "/tmp"}
	guard.Start(context.Background(), install)

	sendMessage(t, test, created.SessionID, "izinkan")
	_, retried := guard.Start(context.Background(), install)
	_, other := guard.Start(context.Background(), harness.MachineCommand{Line: "winget install Git.Git", Directory: "/tmp"})

	if retried != nil || len(machine.started) != 1 || machine.started[0] != install.Line {
		t.Fatalf("retried %v, started %v", retried, machine.started)
	}
	if other == nil {
		t.Fatal("a different risky command ran without approval")
	}
}
