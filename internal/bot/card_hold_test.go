package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

type toolOutcome struct {
	text string
	err  error
}

func duringTurn(test fixture, trigger string, run func() toolOutcome) chan toolOutcome {
	outcomes := make(chan toolOutcome, 1)
	test.harness.mutex.Lock()
	test.harness.onTurn = func(cwd string, text string) {
		if strings.Contains(text, trigger) {
			outcomes <- run()
		}
	}
	test.harness.mutex.Unlock()
	return outcomes
}

func waitForPendingApproval(t *testing.T, test fixture, sessionID string) api.Item {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, item := range items(t, test, sessionID) {
			if item.Kind == api.ItemApproval && item.Card != nil && item.Card.State == api.CardPending && test.sessions.IsWaitingOnCard(sessionID) {
				return item
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("no approval card the turn waits on")
	return api.Item{}
}

func TestARiskyPCCommandWaitsInItsTurnAndStartsWhenAllowed(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	waitIdle(t, test, created.SessionID)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}
	outcomes := duringTurn(test, "push it", func() toolOutcome {
		_, err := guard.Start(context.Background(), harness.MachineCommand{Line: "git push origin main", Directory: "/home/ana/repo"})
		return toolOutcome{err: err}
	})

	sendMessageAsync(t, test, created.SessionID, "push it")
	card := waitForPendingApproval(t, test, created.SessionID)
	startedBeforeAnswer := len(machine.started)
	if _, err := test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "allow"); err != nil {
		t.Fatalf("answer: %v", err)
	}
	outcome := <-outcomes
	waitIdle(t, test, created.SessionID)

	command := card.Card.Command
	if command == nil || command.Line != "git push origin main" || command.Directory != "/home/ana/repo" || command.Reason != reasonPushes {
		t.Fatalf("expected the card to carry the whole command, got %+v", command)
	}
	if startedBeforeAnswer != 0 || outcome.err != nil || len(machine.started) != 1 {
		t.Fatalf("expected the command to start only once allowed, got %v and %v", outcome.err, machine.started)
	}
}

func TestADeniedPCCommandFailsWithTheDenialInItsTurn(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	waitIdle(t, test, created.SessionID)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}
	outcomes := duringTurn(test, "push it", func() toolOutcome {
		_, err := guard.Start(context.Background(), harness.MachineCommand{Line: "git push origin main", Directory: "/home/ana/repo"})
		return toolOutcome{err: err}
	})

	sendMessageAsync(t, test, created.SessionID, "push it")
	card := waitForPendingApproval(t, test, created.SessionID)
	test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "deny")
	outcome := <-outcomes
	waitIdle(t, test, created.SessionID)

	if outcome.err == nil || !strings.Contains(outcome.err.Error(), "The user denied") || len(machine.started) != 0 {
		t.Fatalf("expected the denial and nothing run, got %v and %v", outcome.err, machine.started)
	}
}

func TestAKiroShellCommandStopsWaitingBeforeKiroGivesUp(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	waitIdle(t, test, created.SessionID)
	machine := &recordingMachine{}
	guard := pcGuard{service: test.bots, machine: machine, botID: created.ID, chatSessionID: created.SessionID}
	outcomes := duringTurn(test, "push it", func() toolOutcome {
		_, err := guard.Start(context.Background(), harness.MachineCommand{Line: "git push", Directory: "/tmp", ApprovalWait: 20 * time.Millisecond})
		return toolOutcome{err: err}
	})

	sendMessageAsync(t, test, created.SessionID, "push it")
	outcome := <-outcomes
	waitIdle(t, test, created.SessionID)

	if outcome.err == nil || !strings.Contains(outcome.err.Error(), "End your turn now") {
		t.Fatalf("expected the bot told to end its turn, got %v", outcome.err)
	}
}

func TestRequestApprovalReturnsTheAnswerInsideTheTurn(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	waitIdle(t, test, created.SessionID)
	outcomes := duringTurn(test, "send it", func() toolOutcome {
		result, err := callTool(t, test, created.ID, "request_approval", map[string]any{"action": "Send the invoice to Ana"})
		return toolOutcome{text: result.Text, err: err}
	})

	sendMessageAsync(t, test, created.SessionID, "send it")
	card := waitForPendingApproval(t, test, created.SessionID)
	busyWhileWaiting := test.bots.IsBusy(context.Background(), created.ID)
	test.sessions.AnswerCard(context.Background(), created.SessionID, card.ID, "allow")
	outcome := <-outcomes
	waitIdle(t, test, created.SessionID)

	if busyWhileWaiting {
		t.Fatal("expected a bot waiting on its card not to count as busy, so its computer can move or be released")
	}

	if outcome.err != nil || !strings.Contains(outcome.text, "The user allowed: Send the invoice to Ana") {
		t.Fatalf("expected the answer as the tool's result, got %q %v", outcome.text, outcome.err)
	}
	if strings.Contains(outcome.text, "End your turn") {
		t.Fatalf("expected no end-turn instruction, got %q", outcome.text)
	}
}

func sendMessageAsync(t *testing.T, test fixture, sessionID string, text string) {
	t.Helper()
	if _, err := test.sessions.SendMessage(context.Background(), sessionID, api.SendMessageRequest{Text: text}); err != nil {
		t.Fatalf("send: %v", err)
	}
}
