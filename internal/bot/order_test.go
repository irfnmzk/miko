package bot

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestANewBotGoesToTheTopOfTheList(t *testing.T) {
	test := newFixture(t)
	first := createBot(t, test)
	second := createBot(t, test)

	if second.Position >= first.Position {
		t.Fatalf("new bot position %d should come before %d", second.Position, first.Position)
	}
}

func TestOrderingBotsSavesTheirPositionsAndPlace(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	test.store.CreateSection(ctx, store.Section{ID: "website", Name: "Website"})
	first := createBot(t, test)
	second := createBot(t, test)

	request := api.BotOrderRequest{SectionID: "website", BotIDs: []string{first.ID, second.ID}}
	if err := test.bots.Order(ctx, request); err != nil {
		t.Fatalf("order: %v", err)
	}

	assertPlace(t, test, first.ID, "website", 0)
	assertPlace(t, test, second.ID, "website", 1)
}

func TestOrderingIntoPinnedKeepsTheSection(t *testing.T) {
	test := newFixture(t)
	ctx := context.Background()
	test.store.CreateSection(ctx, store.Section{ID: "website", Name: "Website"})
	created := createBot(t, test)
	if err := test.bots.Order(ctx, api.BotOrderRequest{SectionID: "website", BotIDs: []string{created.ID}}); err != nil {
		t.Fatalf("order into section: %v", err)
	}

	if err := test.bots.Order(ctx, api.BotOrderRequest{Pinned: true, BotIDs: []string{created.ID}}); err != nil {
		t.Fatalf("order into pinned: %v", err)
	}

	record, _ := test.store.Bot(ctx, created.ID)
	if !record.Pinned || record.SectionID != "website" {
		t.Fatalf("expected pinned in website, got pinned=%v section=%q", record.Pinned, record.SectionID)
	}
}

func TestOrderingRefusesAMissingSectionOrARepeatedBot(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	ctx := context.Background()

	if err := test.bots.Order(ctx, api.BotOrderRequest{SectionID: "gone", BotIDs: []string{created.ID}}); err == nil {
		t.Fatal("expected a missing section to be refused")
	}
	if err := test.bots.Order(ctx, api.BotOrderRequest{BotIDs: []string{created.ID, created.ID}}); err == nil {
		t.Fatal("expected a repeated bot to be refused")
	}
}

func assertPlace(t *testing.T, test fixture, botID string, sectionID string, position int) {
	t.Helper()
	record, err := test.store.Bot(context.Background(), botID)
	if err != nil {
		t.Fatalf("read bot: %v", err)
	}
	if record.SectionID != sectionID || record.Position != position || record.Pinned {
		t.Fatalf("bot %s: section %q position %d pinned %v, want section %q position %d", botID, record.SectionID, record.Position, record.Pinned, sectionID, position)
	}
}
