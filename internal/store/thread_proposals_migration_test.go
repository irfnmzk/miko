package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestPendingThreadProposalsAreSkippedAndOtherCardsAreLeftAlone(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	store.CreateSession(ctx, Session{ID: "chat", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	cards := map[string]string{
		"proposal": `{"state":"pending","proposal":true}`,
		"started":  `{"state":"allowed","proposal":true}`,
		"approval": `{"state":"pending"}`,
	}
	for id, payload := range cards {
		store.AddItem(ctx, Item{ID: id, SessionID: "chat", Kind: ItemApproval, Payload: payload, CreatedAt: moment, UpdatedAt: moment})
	}

	store.database.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name = 'migrations/036_no_thread_proposals.sql'`)
	if err := store.migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	want := map[string]string{"proposal": "skipped", "started": "allowed", "approval": "pending"}
	for id, state := range want {
		item, _ := store.Item(ctx, id)
		var payload struct {
			State string `json:"state"`
		}
		json.Unmarshal([]byte(item.Payload), &payload)
		if payload.State != state {
			t.Fatalf("expected %s to be %s, got %s", id, state, payload.State)
		}
	}
}
