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
		session := Session{ID: id, Location: "scratch", Cwd: "/tmp/" + id, CreatedAt: moment, UpdatedAt: moment}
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

func TestMessagesKeepTheOrderTheyWereAdded(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	store.CreateSession(ctx, Session{ID: "session", Location: "scratch", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	store.AddMessage(ctx, Message{ID: "first", SessionID: "session", Role: RoleUser, Text: "hello", CreatedAt: moment})
	store.AddMessage(ctx, Message{ID: "second", SessionID: "session", Role: RoleAssistant, Text: "hi", CreatedAt: moment})

	messages, err := store.Messages(ctx, "session")
	if err != nil {
		t.Fatalf("list messages: %v", err)
	}

	if len(messages) != 2 || messages[0].ID != "first" || messages[1].Role != RoleAssistant {
		t.Fatalf("unexpected messages %+v", messages)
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
	first.CreateSession(ctx, Session{ID: "kept", Location: "scratch", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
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

func TestAProjectPathCanOnlyBeAddedOnce(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	project := Project{ID: "one", Name: "miko", Path: "/code/miko", CreatedAt: time.Now()}
	store.CreateProject(ctx, project)

	project.ID = "two"
	err := store.CreateProject(ctx, project)

	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("expected ErrDuplicate, got %v", err)
	}
}

func TestDeletingAProjectKeepsItsSessionsWithoutAProject(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Now()
	store.CreateProject(ctx, Project{ID: "project", Name: "miko", Path: "/code/miko", CreatedAt: moment})
	store.CreateSession(ctx, Session{ID: "session", Location: "folder", Cwd: "/code/miko", ProjectID: "project", CreatedAt: moment, UpdatedAt: moment})

	if err := store.DeleteProject(ctx, "project"); err != nil {
		t.Fatalf("delete project: %v", err)
	}

	session, _ := store.Session(ctx, "session")
	if session.ProjectID != "" {
		t.Fatalf("expected the session to lose its project, got %q", session.ProjectID)
	}
}
