package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestABotCreatedWithoutANameIsCalledNewBotAndAsksForOne(t *testing.T) {
	test := newFixture(t)

	created, err := test.bots.Create(context.Background(), api.CreateBotRequest{})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	waitIdle(t, test, created.SessionID)

	if created.Name != unnamedBotName {
		t.Fatalf("expected %q, got %q", unnamedBotName, created.Name)
	}
	if prompt := test.harness.lastPrompt(); !strings.Contains(prompt, "have no name yet") {
		t.Fatalf("expected the greeting to ask for a name, got %q", prompt)
	}
}

func TestTheBotRenamesItselfWithSetName(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	result, err := callTool(t, test, created.ID, "set_name", map[string]any{"name": "  Scout "})
	if err != nil {
		t.Fatalf("set name: %v", err)
	}

	record, _ := test.store.Bot(context.Background(), created.ID)
	if record.Name != "Scout" {
		t.Fatalf("expected Scout, got %q", record.Name)
	}
	if !strings.Contains(result.Text, "Scout") {
		t.Fatalf("expected the result to confirm the name, got %+v", result)
	}
}

func TestAnEmptyNameFromTheBotIsRefused(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	result, err := callTool(t, test, created.ID, "set_name", map[string]any{"name": " "})

	record, _ := test.store.Bot(context.Background(), created.ID)
	if record.Name != "Homelab watch" {
		t.Fatalf("expected the name kept, got %q (result %+v, error %v)", record.Name, result, err)
	}
}

func TestABotMovesIntoAnExistingSectionOnly(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()
	test.store.CreateSection(ctx, store.Section{ID: "website", Name: "Website"})
	missing := "gone"
	existing := "website"

	if _, err := test.bots.Update(ctx, created.ID, api.UpdateBotRequest{SectionID: &missing}); err == nil {
		t.Fatal("expected a missing section to be refused")
	}
	moved, err := test.bots.Update(ctx, created.ID, api.UpdateBotRequest{SectionID: &existing})
	if err != nil {
		t.Fatalf("move: %v", err)
	}

	if moved.SectionID != "website" {
		t.Fatalf("expected the bot in website, got %q", moved.SectionID)
	}
}
