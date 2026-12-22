package server

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

func TestSharedMemberCannotChangeBotSessionControls(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	moment := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	owner := store.Member{ID: "owner", Role: store.RoleOwner, CreatedAt: moment, UpdatedAt: moment}
	shared := store.Member{ID: "shared", Role: store.RoleMember, CreatedAt: moment, UpdatedAt: moment}
	for _, person := range []store.Member{owner, shared} {
		if err := database.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	if err := database.CreateSession(ctx, store.Session{ID: "chat", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create chat: %v", err)
	}
	if err := database.CreateBot(ctx, store.Bot{ID: "bot", OwnerID: owner.ID, Name: "Bot", SessionID: "chat", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := database.SetBotShares(ctx, "bot", []string{shared.ID}, false); err != nil {
		t.Fatalf("share bot: %v", err)
	}
	server := &Server{store: database, bots: bot.NewService(bot.Options{Store: database})}

	if err := server.ownSession(member.WithCurrent(ctx, owner), "chat"); err != nil {
		t.Fatalf("owner cannot control chat: %v", err)
	}
	if err := server.ownSession(member.WithCurrent(ctx, shared), "chat"); err == nil {
		t.Fatal("shared member can control chat")
	}
}
