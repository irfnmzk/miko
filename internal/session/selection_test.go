package session

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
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

func TestImagesAreSavedAndSentWithThePrompt(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	image := api.NewAttachment{Name: "shot.png", MimeType: "image/png", Data: base64.StdEncoding.EncodeToString([]byte("png-bytes"))}

	sent, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Attachments: []api.NewAttachment{image}})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	items := turnFinishes(t, test, created.ID)

	if len(sent.Attachments) != 1 || len(items[0].Attachments) != 1 || items[0].Attachments[0].Name != "shot.png" {
		t.Fatalf("expected the attachment on the user message, got %+v", items[0])
	}
	path, _ := test.service.AttachmentPath(sent.Attachments[0].ID)
	if saved, _ := os.ReadFile(path); string(saved) != "png-bytes" || filepath.Dir(path) == "" {
		t.Fatalf("unexpected saved file %q", saved)
	}
	if len(fake.prompts) != 1 || len(fake.prompts[0].Images) != 1 || fake.prompts[0].Images[0].MimeType != "image/png" {
		t.Fatalf("expected the image in the prompt, got %+v", fake.prompts)
	}
}

func TestOnlyImagesCanBeAttached(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	_, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "x", Attachments: []api.NewAttachment{{Name: "a.sh", MimeType: "text/x-sh", Data: "eA=="}}})

	expectProblem(t, err, "Only images")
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
