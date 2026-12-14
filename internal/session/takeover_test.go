package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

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

func takeoverStates(t *testing.T, test fixture, sessionID string) []api.TakeoverState {
	t.Helper()
	states := []api.TakeoverState{}
	for _, item := range itemsOfKind(turnFinishes(t, test, sessionID), api.ItemTakeover) {
		states = append(states, item.Takeover.State)
	}
	return states
}

func TestANewTakeoverRequestReplacesTheOpenOne(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	test.service.RequestTakeover(ctx, created.ID, "Sign in to GitHub")

	test.service.RequestTakeover(ctx, created.ID, "Solve the captcha")

	states := takeoverStates(t, test, created.ID)
	if len(states) != 2 || states[0] != api.TakeoverReplaced || states[1] != api.TakeoverPending {
		t.Fatalf("expected the first replaced and the second open, got %v", states)
	}
}

func TestCancellingClosesTheRequestWithoutWakingTheBot(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	request := pendingTakeover(t, test, created.ID)

	err := test.service.CancelTakeovers(ctx, created.ID)

	if err != nil || takeoverStates(t, test, created.ID)[0] != api.TakeoverCancelled || promptCount(test.harness) != 0 {
		t.Fatalf("expected a cancelled card and no turn, got %v and %d prompts", err, promptCount(test.harness))
	}
	if err := test.service.AnswerTakeover(ctx, created.ID, request.ID, api.TakeoverDone); !errors.Is(err, ErrTakeoverAnswered) {
		t.Fatalf("a cancelled request cannot be answered, got %v", err)
	}
	if err := test.service.CancelTakeovers(ctx, created.ID); !errors.Is(err, ErrNoOpenTakeover) {
		t.Fatalf("expected no open request left, got %v", err)
	}
}

func TestAnUnansweredRequestExpiresAfterThirtyMinutesAndTheBotHearsOfIt(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	hooks := &recordingHooks{}
	test.service.SetHooks(hooks)
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	test.service.options.Now = func() time.Time { return now }
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	pendingTakeover(t, test, created.ID)

	now = now.Add(29 * time.Minute)
	test.service.ExpireTakeovers(ctx)
	stillOpen := takeoverStates(t, test, created.ID)[0]
	now = now.Add(2 * time.Minute)
	test.service.ExpireTakeovers(ctx)

	if stillOpen != api.TakeoverPending || takeoverStates(t, test, created.ID)[0] != api.TakeoverExpired {
		t.Fatalf("expected open at 29 min and expired at 31 min, got %v then %v", stillOpen, takeoverStates(t, test, created.ID))
	}
	if promptCount(test.harness) != 0 {
		t.Fatal("an expired request must not start a turn")
	}
	sendAndWait(t, test, created.ID, "hello")
	if notes := hooks.last().Notes; len(notes) != 1 || !strings.Contains(notes[0], "expired unanswered") || !strings.Contains(notes[0], "Sign in to GitHub") {
		t.Fatalf("expected the expiry note on the next turn, got %v", notes)
	}
}

func TestOnlyBotsWithAnOpenTakeoverAreKeptAwake(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	open := botChat(t, test)
	closed := botChat(t, test)
	test.store.LinkSessionToBot(ctx, open.ID, "bot-open")
	test.store.LinkSessionToBot(ctx, closed.ID, "bot-closed")
	test.service.RequestTakeover(ctx, open.ID, "Sign in")
	test.service.RequestTakeover(ctx, closed.ID, "Sign in")
	test.service.CancelTakeovers(ctx, closed.ID)

	bots := test.service.BotsWithOpenTakeover(ctx)

	if len(bots) != 1 || bots[0] != "bot-open" {
		t.Fatalf("expected only bot-open, got %v", bots)
	}
}
