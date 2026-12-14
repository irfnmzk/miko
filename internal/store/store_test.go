package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestSessionsAreListedNewestFirst(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	for index, id := range []string{"older", "newer"} {
		moment := start.Add(time.Duration(index) * time.Minute)
		session := Session{ID: id, Location: "bot", Cwd: "/tmp/" + id, CreatedAt: moment, UpdatedAt: moment}
		if err := store.CreateSession(ctx, session); err != nil {
			t.Fatalf("create session: %v", err)
		}
	}

	sessions, err := store.Sessions(ctx)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}

	if len(sessions) != 2 || sessions[0].ID != "newer" || sessions[1].ID != "older" {
		t.Fatalf("expected newer then older, got %+v", sessions)
	}
}

func TestItemsKeepTheOrderTheyWereAdded(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	store.CreateSession(ctx, Session{ID: "session", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	store.AddItem(ctx, Item{ID: "first", SessionID: "session", Kind: ItemMessage, Role: RoleUser, Text: "hello", CreatedAt: moment, UpdatedAt: moment})
	store.AddItem(ctx, Item{ID: "second", SessionID: "session", Kind: ItemToolCall, Payload: "{}", CreatedAt: moment, UpdatedAt: moment})
	store.UpdateItem(ctx, Item{ID: "first", Text: "hello there", UpdatedAt: moment})

	items, err := store.Items(ctx, "session")
	if err != nil {
		t.Fatalf("list items: %v", err)
	}

	if len(items) != 2 || items[0].Text != "hello there" || items[1].Kind != ItemToolCall {
		t.Fatalf("unexpected items %+v", items)
	}
}

func TestRunningTurnsAreRemembered(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	store.CreateSession(ctx, Session{ID: "busy", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	store.CreateSession(ctx, Session{ID: "idle", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	store.SetTurnRunning(ctx, "busy", true)

	ids, err := store.SessionsWithRunningTurns(ctx)
	if err != nil {
		t.Fatalf("list running: %v", err)
	}

	if len(ids) != 1 || ids[0] != "busy" {
		t.Fatalf("expected only busy, got %v", ids)
	}
}

func TestReadingAMissingSessionReportsNotFound(t *testing.T) {
	store := openTestStore(t)

	_, err := store.Session(context.Background(), "missing")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestReopeningKeepsSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "miko.db")
	ctx := context.Background()
	moment := time.Now()
	first, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	first.CreateSession(ctx, Session{ID: "kept", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer second.Close()

	if _, err := second.Session(ctx, "kept"); err != nil {
		t.Fatalf("expected session after reopen: %v", err)
	}
}
