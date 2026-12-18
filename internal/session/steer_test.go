package session

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestAMessageDuringATurnSteersItWhenTheHarnessCan(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{}), steerable: true, takesSteers: true}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "first"})
	waitUntil(t, func() bool {
		return test.service.runningTurn(created.ID) != nil && test.service.runningTurn(created.ID).harnessID() != ""
	})

	steered, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "use the other branch"})
	fake.mutex.Lock()
	close(fake.release)
	fake.release = nil
	fake.mutex.Unlock()
	turnFinishes(t, test, created.ID)

	if err != nil || !steered.Steered || steered.Text != "use the other branch" {
		t.Fatalf("expected a steered message, got %+v and %v", steered, err)
	}
	if len(fake.steers) != 1 || len(fake.prompts) != 1 {
		t.Fatalf("expected one steer and no second turn, got %v and %d prompts", fake.steers, len(fake.prompts))
	}
}

func TestASteerTheHarnessNeverTookRunsAsTheNextTurn(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{}), steerable: true}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "first"})
	waitUntil(t, func() bool {
		return test.service.runningTurn(created.ID) != nil && test.service.runningTurn(created.ID).harnessID() != ""
	})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "also add tests"})
	fake.mutex.Lock()
	close(fake.release)
	fake.release = nil
	fake.mutex.Unlock()

	waitUntil(t, func() bool {
		fake.mutex.Lock()
		defer fake.mutex.Unlock()
		return len(fake.prompts) == 2
	})
	turnFinishes(t, test, created.ID)
	if last := fake.prompts[1].Text; last != "also add tests" {
		t.Fatalf("expected the untaken message as the next turn, got %q", last)
	}
}

func TestAMessageDuringATurnIsRefusedWhenTheHarnessCannotSteer(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "first"})
	waitUntil(t, func() bool { return test.service.isRunning(created.ID) })

	_, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "second"})
	test.service.Cancel(ctx, created.ID)
	turnFinishes(t, test, created.ID)

	if !errors.Is(err, ErrTurnRunning) || len(fake.steers) != 0 {
		t.Fatalf("expected ErrTurnRunning and no steer, got %v and %v", err, fake.steers)
	}
}

func TestWritingClosesAPendingSignInCardSoTheBotWakesOnce(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	link := api.SignInLink{Service: "GitHub", URL: "https://github.com/login/device", Domain: "github.com"}
	card, _ := test.service.RequestSignIn(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Please sign in to GitHub", SignIn: &link})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "done"})
	turnFinishes(t, test, created.ID)

	settled, _ := test.store.Item(ctx, card.ID)
	if decodeCard(settled.Payload).State != api.CardSkipped {
		t.Fatalf("expected the sign-in card skipped, got %+v", decodeCard(settled.Payload))
	}
	if _, err := test.service.AnswerCard(ctx, created.ID, card.ID, "done"); !errors.Is(err, ErrCardAnswered) {
		t.Fatalf("expected a later Done refused, got %v", err)
	}
}

func TestWritingClosesEveryOpenCardAndTellsTheBotWhichOnes(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	question, _ := test.service.AskUser(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Anything else, or close it?", Choices: []string{"Close it", "Continue"}})
	approval, _ := test.service.RequestApproval(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Send the invoice"})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "add the 2025 controversies too"})
	turnFinishes(t, test, created.ID)

	asked, _ := test.store.Item(ctx, question.ID)
	allowed, _ := test.store.Item(ctx, approval.ID)
	if decodeCard(asked.Payload).State != api.CardSkipped {
		t.Fatalf("expected the question skipped, got %+v", decodeCard(asked.Payload))
	}
	if decodeCard(allowed.Payload).State != api.CardSkipped {
		t.Fatalf("expected the approval skipped, got %+v", decodeCard(allowed.Payload))
	}
	prompt := lastPrompt(test.harness)
	if !strings.Contains(prompt, "- Send the invoice") || !strings.Contains(prompt, "- Anything else, or close it?") || !strings.Contains(prompt, "add the 2025 controversies too") {
		t.Fatalf("expected the closed cards and the reply in the prompt, got %q", prompt)
	}
}

func TestWritingClosesAnOpenTakeover(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	request := pendingTakeover(t, test, created.ID)

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "done, I solved it"})
	turnFinishes(t, test, created.ID)

	settled, _ := test.store.Item(ctx, request.ID)
	if decodeTakeover(settled.Payload).State != api.TakeoverSkipped {
		t.Fatalf("expected the takeover skipped, got %+v", decodeTakeover(settled.Payload))
	}
}

func TestATurnMayAskForApprovalOnlyOnce(t *testing.T) {
	release := make(chan struct{})
	test := newFixture(t, &fakeHarness{release: release})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "install rust"})
	waitUntil(t, func() bool { return promptCount(test.harness) == 1 })

	_, first := test.service.RequestApproval(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Install Rust"})
	_, second := test.service.RequestApproval(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Check prerequisites"})
	close(release)
	turnFinishes(t, test, created.ID)
	_, afterTheTurn := test.service.RequestApproval(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Install Git"})

	if first != nil || !errors.Is(second, ErrApprovalAlreadyAsked) || afterTheTurn != nil {
		t.Fatalf("first %v, second %v, after the turn %v", first, second, afterTheTurn)
	}
}
