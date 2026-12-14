package session

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func pendingTakeover(t *testing.T, test fixture, sessionID string) api.Item {
	t.Helper()
	if err := test.service.RequestTakeover(context.Background(), sessionID, "Sign in to GitHub"); err != nil {
		t.Fatalf("request takeover: %v", err)
	}
	requests := itemsOfKind(turnFinishes(t, test, sessionID), api.ItemTakeover)
	if len(requests) != 1 {
		t.Fatalf("expected one takeover item, got %d", len(requests))
	}
	return requests[0]
}

func promptCount(fake *fakeHarness) int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.prompts)
}

func lastPrompt(fake *fakeHarness) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.prompts[len(fake.prompts)-1].Text
}

func TestATakeoverRequestIsSavedAsAPendingCardWithItsReason(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	created, _ := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationScratch})

	request := pendingTakeover(t, test, created.ID)

	if request.Text != "Sign in to GitHub" || request.Takeover == nil || request.Takeover.State != api.TakeoverPending {
		t.Fatalf("unexpected takeover item: %+v", request)
	}
}

func TestAnsweringDoneMarksTheCardAndContinuesTheBotWithoutAChatMessage(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"signed in, carrying on"}})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)

	if err := test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverDone); err != nil {
		t.Fatalf("answer: %v", err)
	}

	waitUntil(t, func() bool { return promptCount(test.harness) == 1 })
	items := turnFinishes(t, test, created.ID)
	if state := itemsOfKind(items, api.ItemTakeover)[0].Takeover.State; state != api.TakeoverDone {
		t.Fatalf("expected done, got %s", state)
	}
	for _, item := range itemsOfKind(items, api.ItemMessage) {
		if item.Role == "user" {
			t.Fatalf("the continuation must not add a user message, got %q", item.Text)
		}
	}
	if prompt := lastPrompt(test.harness); !strings.Contains(prompt, "finished this step") || !strings.Contains(prompt, "Sign in to GitHub") {
		t.Fatalf("unexpected continuation prompt: %q", prompt)
	}
}

func TestSkippingTellsTheBotNotToAssumeTheStepWasDone(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)

	test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverSkipped)

	waitUntil(t, func() bool { return promptCount(test.harness) == 1 })
	turnFinishes(t, test, created.ID)
	if prompt := lastPrompt(test.harness); !strings.Contains(prompt, "without assuming it was done") {
		t.Fatalf("unexpected continuation prompt: %q", prompt)
	}
}

func TestATakeoverIsAnsweredOnlyOnce(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)
	test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverDone)
	turnFinishes(t, test, created.ID)

	err := test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverSkipped)

	if !errors.Is(err, ErrTakeoverAnswered) {
		t.Fatalf("expected ErrTakeoverAnswered, got %v", err)
	}
}

func TestAnAnswerWhileTheBotIsStillWorkingContinuesAfterThatTurnEnds(t *testing.T) {
	release := make(chan struct{})
	test := newFixture(t, &fakeHarness{release: release})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "still going"})
	waitUntil(t, func() bool { return promptCount(test.harness) == 1 })

	if err := test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverDone); err != nil {
		t.Fatalf("answer: %v", err)
	}
	close(release)

	waitUntil(t, func() bool { return promptCount(test.harness) == 2 })
	turnFinishes(t, test, created.ID)
	if prompt := lastPrompt(test.harness); !strings.Contains(prompt, "finished this step") {
		t.Fatalf("unexpected continuation prompt: %q", prompt)
	}
}

func TestOnlyTakeoverItemsOfThisSessionCanBeAnswered(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	other, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)

	err := test.service.AnswerTakeover(ctx, other.ID, request.ID, api.TakeoverDone)

	if err == nil {
		t.Fatal("answering from another session must fail")
	}
}
