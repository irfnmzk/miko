package store

import (
	"context"
	"testing"
	"time"
)

func TestBotPositionsMigrationKeepsTheNewestActivityFirst(t *testing.T) {
	store := openStoreBefore(t, "migrations/050_bot_positions.sql")
	ctx := context.Background()
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	seedBot(t, store, "quiet", start)
	seedBot(t, store, "chatty", start.Add(time.Hour))
	seedBot(t, store, "newest", start.Add(2*time.Hour))
	reply := Item{ID: "reply", SessionID: "chatty-chat", Kind: ItemMessage, Role: RoleAssistant, Text: "done", CreatedAt: start.Add(3 * time.Hour), UpdatedAt: start.Add(3 * time.Hour)}
	if err := store.AddItem(ctx, reply); err != nil {
		t.Fatalf("add reply: %v", err)
	}

	if err := store.migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	for botID, want := range map[string]int{"chatty": 0, "newest": 1, "quiet": 2} {
		bot, err := store.Bot(ctx, botID)
		if err != nil {
			t.Fatalf("read %s: %v", botID, err)
		}
		if bot.Position != want {
			t.Errorf("%s position = %d, want %d", botID, bot.Position, want)
		}
	}
}

func seedBot(t *testing.T, store *Store, botID string, createdAt time.Time) {
	t.Helper()
	ctx := context.Background()
	chat := Session{ID: botID + "-chat", Title: botID, CreatedAt: createdAt, UpdatedAt: createdAt}
	if err := store.CreateSession(ctx, chat); err != nil {
		t.Fatalf("create session: %v", err)
	}
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bots (id, owner_id, name, session_id, created_at, updated_at) VALUES (?, 'owner', ?, ?, ?, ?)`,
		botID, botID, chat.ID, formatTime(createdAt), formatTime(createdAt))
	if err != nil {
		t.Fatalf("seed bot %s: %v", botID, err)
	}
}
