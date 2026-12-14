package session

import (
	"context"
	"errors"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestTheSessionsModelIsAppliedBeforeEachPrompt(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch, Model: "claude-opus-5.5", ModelOptions: map[string]string{"reasoningEffort": "max"}})

	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})
	turnFinishes(t, test, created.ID)

	if created.Harness != "kiro" || len(fake.selections) != 1 || fake.selections[0].Model != "claude-opus-5.5" || fake.selections[0].Options["reasoningEffort"] != "max" {
		t.Fatalf("unexpected selection %+v on %+v", fake.selections, created)
	}
}

func TestTheModelCanChangeButTheAgentIsLockedAfterTheFirstMessage(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})
	turnFinishes(t, test, created.ID)

	updated, err := test.service.SetSelection(ctx, created.ID, api.SelectionRequest{Harness: "kiro", Model: "glm-5"})
	_, unknown := test.service.SetSelection(ctx, created.ID, api.SelectionRequest{Harness: "codex"})

	if err != nil || updated.Model != "glm-5" {
		t.Fatalf("expected the model to change, got %+v, %v", updated, err)
	}
	expectProblem(t, unknown, "Unknown agent")
}

func TestCompactNeedsAStartedSession(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	early := test.service.RunCommand(ctx, created.ID, "compact")
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "hi"})
	turnFinishes(t, test, created.ID)
	later := test.service.RunCommand(ctx, created.ID, "compact")

	expectProblem(t, early, "Send a message first")
	if later != nil || len(fake.commands) != 1 || errors.Is(later, ErrTurnRunning) {
		t.Fatalf("expected compact to run, got %v and %v", later, fake.commands)
	}
}
