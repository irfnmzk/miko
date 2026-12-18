package thread

import (
	"context"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

func (test fixture) say(t *testing.T, sessionID string, text string, at time.Time) {
	t.Helper()
	item := store.Item{ID: "item-" + at.Format("150405.000"), SessionID: sessionID, Kind: store.ItemMessage, Role: store.RoleAssistant, Text: text, CreatedAt: at, UpdatedAt: at}
	if err := test.store.AddItem(context.Background(), item); err != nil {
		t.Fatalf("add item: %v", err)
	}
}

func TestABotsPagesComeFromEveryChatNewestFirstAndOnce(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Competitor pricing")
	base := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	test.say(t, test.bot.SessionID, `::miko-page{file="sales.html" title="Sales"}`, base)
	test.say(t, started.SessionID, `::miko-page{file="threads/`+started.ID+`/pricing.html" title="Pricing"}`, base.Add(time.Minute))
	test.say(t, started.SessionID, `::miko-page{file="pricing.html" title="Pricing v2"}`, base.Add(2*time.Minute))

	pages, err := test.service.Pages(context.Background(), test.bot.ID)
	if err != nil {
		t.Fatalf("pages: %v", err)
	}

	if len(pages) != 2 {
		t.Fatalf("expected two pages, got %+v", pages)
	}
	if pages[0].Title != "Pricing v2" || pages[0].SessionID != started.SessionID || pages[0].TaskTitle != "Competitor pricing" {
		t.Fatalf("expected the task's newest page first, got %+v", pages[0])
	}
	if pages[1].File != "sales.html" || pages[1].SessionID != test.bot.SessionID || pages[1].TaskID != "" {
		t.Fatalf("expected the main chat's page second, got %+v", pages[1])
	}
}

func TestATaskCarriesTheTimeOfItsThreadsLastReply(t *testing.T) {
	test := newFixture(t)
	started := test.start(t, "Competitor pricing")
	at := time.Date(2026, 12, 18, 10, 30, 0, 0, time.UTC)
	test.say(t, started.SessionID, "Here are the prices.", at)

	task, err := test.service.Task(context.Background(), started.TaskID)
	if err != nil {
		t.Fatalf("task: %v", err)
	}

	if task.Thread == nil || task.Thread.LastReply != formatTime(at) {
		t.Fatalf("expected the last reply at %s, got %+v", formatTime(at), task.Thread)
	}
}
