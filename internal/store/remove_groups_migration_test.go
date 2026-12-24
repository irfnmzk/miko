package store

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestRemoveGroupsMigrationUpgradesPopulatedGroupAndTaskThread(t *testing.T) {
	store := openStoreBeforeRemoveGroupsMigration(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	for _, id := range []string{"bot-session", "group-session", "thread-session", "kept-session"} {
		if err := store.CreateSession(ctx, Session{ID: id, Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	if _, err := store.database.ExecContext(ctx, `INSERT INTO bots (id, owner_id, name, session_id, created_at, updated_at) VALUES ('bot', 'owner', 'Bot', 'bot-session', ?, ?)`, formatTime(moment), formatTime(moment)); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if _, err := store.database.ExecContext(ctx, `INSERT INTO groups (id, name, session_id, created_at, updated_at) VALUES ('group', 'Group', 'group-session', ?, ?)`, formatTime(moment), formatTime(moment)); err != nil {
		t.Fatalf("create group: %v", err)
	}
	if err := store.CreateBotTask(ctx, BotTask{ID: "group-task", BotID: "bot", Title: "Group task", Status: TaskWorking, CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create group task: %v", err)
	}
	if _, err := store.database.ExecContext(ctx, `UPDATE bot_tasks SET group_id = 'group', bot_id = NULL WHERE id = 'group-task'`); err != nil {
		t.Fatalf("associate group task: %v", err)
	}
	if err := store.CreateThread(ctx, Thread{ID: "group-thread", BotID: "bot", SessionID: "thread-session", TaskID: "group-task", Title: "Group thread", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create group thread: %v", err)
	}
	for _, sessionID := range []string{"group-session", "thread-session"} {
		if err := store.AddItem(ctx, Item{ID: sessionID + "-item", SessionID: sessionID, Kind: ItemMessage, Role: RoleUser, Text: "remove", CreatedAt: moment, UpdatedAt: moment}); err != nil {
			t.Fatalf("add %s item: %v", sessionID, err)
		}
	}

	if err := store.migrate(ctx); err != nil {
		t.Fatalf("upgrade populated group: %v", err)
	}
	for _, id := range []string{"group-session", "thread-session"} {
		if _, err := store.Session(ctx, id); err != ErrNotFound {
			t.Errorf("removed session %s = %v, want not found", id, err)
		}
	}
	if _, err := store.Thread(ctx, "group-thread"); err != ErrNotFound {
		t.Errorf("removed thread = %v, want not found", err)
	}
	if _, err := store.BotTask(ctx, "group-task"); err != ErrNotFound {
		t.Errorf("removed task = %v, want not found", err)
	}
	if _, err := store.Session(ctx, "kept-session"); err != nil {
		t.Errorf("kept session: %v", err)
	}
	if _, err := store.database.ExecContext(ctx, `SELECT * FROM groups`); err == nil {
		t.Error("groups table still exists")
	}
}

func openStoreBeforeRemoveGroupsMigration(t *testing.T) *Store {
	t.Helper()
	return openStoreBefore(t, "migrations/047_remove_groups.sql")
}

func openStoreBefore(t *testing.T, firstSkipped string) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "miko.db")
	database, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	store := &Store{database: database}
	t.Cleanup(func() { database.Close() })
	if _, err := database.Exec(`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY)`); err != nil {
		t.Fatalf("create migration history: %v", err)
	}

	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		t.Fatalf("list migrations: %v", err)
	}
	sort.Strings(names)
	for _, name := range names {
		if name >= firstSkipped {
			break
		}
		statements, err := migrationFiles.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if _, err := database.Exec(string(statements)); err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
		if _, err := database.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name); err != nil {
			t.Fatalf("record %s: %v", name, err)
		}
	}
	return store
}
