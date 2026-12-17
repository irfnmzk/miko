package session

import (
	"context"
	"errors"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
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

func TestWritingClosesAPendingProposalCard(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	card, err := test.service.RequestProposal(ctx, CardRequest{ChatSessionID: created.ID, BotSessionID: created.ID, Text: "Do task Fix login in a new thread?"})
	if err != nil {
		t.Fatalf("proposal: %v", err)
	}

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "just do it here"})
	turnFinishes(t, test, created.ID)

	settled, _ := test.store.Item(ctx, card.ID)
	if decodeCard(settled.Payload).State != api.CardSkipped || settled.Kind != store.ItemApproval {
		t.Fatalf("expected the proposal skipped, got %+v", decodeCard(settled.Payload))
	}
}
