package bot

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

func addMessage(t *testing.T, test fixture, sessionID string, role store.Role, text string, payload string) store.Item {
	t.Helper()
	moment := time.Date(2026, 11, 2, 9, len(text)%60, 0, 0, time.UTC)
	item := store.Item{ID: newID(), SessionID: sessionID, Kind: store.ItemMessage, Role: role, Text: text, Payload: payload, CreatedAt: moment, UpdatedAt: moment}
	if err := test.store.AddItem(context.Background(), item); err != nil {
		t.Fatalf("add message: %v", err)
	}
	return item
}

func TestSearchHistoryFindsMessagesWithEveryWordNewestFirst(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	addMessage(t, test, created.SessionID, store.RoleUser, "The NAS disk sda is failing", "")
	addMessage(t, test, created.SessionID, store.RoleUser, "what about lunch?", "")
	addMessage(t, test, created.SessionID, store.RoleAssistant, "Disk sdb on the NAS looks fine.", `{"routine":"Disk check"}`)

	reply, err := callTool(t, test, created.ID, "search_history", map[string]any{"query": "nas DISK"})

	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if !strings.HasPrefix(reply.Text, "2 messages") || strings.Contains(reply.Text, "lunch") {
		t.Fatalf("expected the two NAS messages, got %q", reply.Text)
	}
	if strings.Index(reply.Text, "routine Disk check") > strings.Index(reply.Text, "user:") {
		t.Fatalf("expected the newest, the routine result, first: %q", reply.Text)
	}
}

func TestSearchHistoryTreatsWildcardsAsPlainText(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	addMessage(t, test, created.SessionID, store.RoleUser, "nothing to see", "")

	reply, _ := callTool(t, test, created.ID, "search_history", map[string]any{"query": "%"})

	if reply.Text != noMatchesAnswer {
		t.Fatalf("a percent sign must not match everything, got %q", reply.Text)
	}
}

func TestSearchHistoryNeverReachesAnotherBotsChat(t *testing.T) {
	test := newFixture(t)
	mine := createBot(t, test)
	other := createBot(t, test)
	addMessage(t, test, other.SessionID, store.RoleUser, "secret project orchid", "")

	reply, _ := callTool(t, test, mine.ID, "search_history", map[string]any{"query": "orchid"})

	if reply.Text != noMatchesAnswer {
		t.Fatalf("expected nothing from another bot, got %q", reply.Text)
	}
}

func TestReadHistoryShowsTheExchangeAroundAMessage(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	addMessage(t, test, created.SessionID, store.RoleUser, "Which invoice is late?", "")
	found := addMessage(t, test, created.SessionID, store.RoleAssistant, "Invoice 2026-031 from Acme.", "")
	addMessage(t, test, created.SessionID, store.RoleUser, "Remind them Friday.", "")

	reply, err := callTool(t, test, created.ID, "read_history", map[string]any{"message": found.ID, "around": 1})

	if err != nil {
		t.Fatalf("read: %v", err)
	}
	for _, want := range []string{"Which invoice is late?", "Invoice 2026-031 from Acme.", "(the one you looked up)", "Remind them Friday."} {
		if !strings.Contains(reply.Text, want) {
			t.Fatalf("expected %q in %q", want, reply.Text)
		}
	}
}

func TestReadHistoryRefusesAnUnknownMessage(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)

	_, err := callTool(t, test, created.ID, "read_history", map[string]any{"message": "nope"})

	if err == nil {
		t.Fatal("an unknown message id must be refused")
	}
}

func TestSearchHistoryFindsARoutinesResultsByItsName(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	addMessage(t, test, created.SessionID, store.RoleAssistant, "All three drives are healthy.", `{"routine":"Disk check"}`)
	addMessage(t, test, created.SessionID, store.RoleUser, "Please check things", `{"attachments":[{"name":"disk.png"}]}`)

	reply, _ := callTool(t, test, created.ID, "search_history", map[string]any{"query": "disk check"})

	if !strings.HasPrefix(reply.Text, "1 message,") || !strings.Contains(reply.Text, "All three drives are healthy.") {
		t.Fatalf("expected the routine's result found by its name, got %q", reply.Text)
	}
}
