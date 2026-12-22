package access

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestTaskUpdatesReachSharedBotMembers(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	moment := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	for _, person := range []store.Member{
		{ID: "owner", Role: store.RoleOwner, CreatedAt: moment, UpdatedAt: moment},
		{ID: "member", Role: store.RoleMember, CreatedAt: moment, UpdatedAt: moment},
	} {
		if err := database.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	if err := database.CreateSession(ctx, store.Session{ID: "chat", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	if err := database.CreateBot(ctx, store.Bot{ID: "bot", OwnerID: "owner", Name: "Bot", SessionID: "chat", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := database.SetBotShares(ctx, "bot", []string{"member"}, false); err != nil {
		t.Fatalf("share bot: %v", err)
	}

	_, audience := NewAudience(database).Of(api.Event{Type: api.EventTasksChanged, BotID: "bot"})
	if !reflect.DeepEqual(audience, []string{"member", "owner"}) {
		t.Fatalf("task audience = %v, want owner and shared member", audience)
	}
}
