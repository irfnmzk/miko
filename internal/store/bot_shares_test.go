package store

import (
	"context"
	"testing"
	"time"
)

func TestSharedBotsAreVisibleToTheirMembers(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	for _, person := range []Member{
		{ID: "owner", Name: "Owner", Role: RoleOwner, CreatedAt: now, UpdatedAt: now},
		{ID: "rina", Name: "Rina", Role: RoleMember, CreatedAt: now, UpdatedAt: now},
	} {
		if err := store.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	if err := store.CreateSession(ctx, Session{ID: "chat", BotID: "bot", Location: "bot", Cwd: "/tmp", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := store.CreateBot(ctx, Bot{ID: "bot", OwnerID: "owner", Name: "Scout", SessionID: "chat", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := store.SetBotShares(ctx, "bot", []string{"rina"}, false); err != nil {
		t.Fatalf("share bot: %v", err)
	}

	bots, err := store.BotsVisibleTo(ctx, "rina")
	if err != nil || len(bots) != 1 || bots[0].ID != "bot" {
		t.Fatalf("expected Rina to see the shared bot, got %v, %v", bots, err)
	}
	sessions, err := store.SessionsVisibleTo(ctx, "rina")
	if err != nil || len(sessions) != 1 || sessions[0].ID != "chat" {
		t.Fatalf("expected Rina to see the shared chat, got %v, %v", sessions, err)
	}
	audience, err := store.SessionAudience(ctx, "chat")
	if err != nil || len(audience) != 2 {
		t.Fatalf("expected owner and Rina in the chat audience, got %v, %v", audience, err)
	}
}

func TestSharingWithEveryoneIncludesCurrentMembers(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	now := time.Now()
	for _, person := range []Member{
		{ID: "owner", Role: RoleOwner, CreatedAt: now, UpdatedAt: now},
		{ID: "rina", Role: RoleMember, CreatedAt: now, UpdatedAt: now},
		{ID: "ada", Role: RoleMember, CreatedAt: now, UpdatedAt: now},
	} {
		if err := store.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	if err := store.CreateSession(ctx, Session{ID: "chat", BotID: "bot", Location: "bot", Cwd: "/tmp", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := store.CreateBot(ctx, Bot{ID: "bot", OwnerID: "owner", Name: "Scout", SessionID: "chat", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := store.SetBotShares(ctx, "bot", nil, true); err != nil {
		t.Fatalf("share bot with everyone: %v", err)
	}
	for _, memberID := range []string{"rina", "ada"} {
		audience, err := store.BotAudience(ctx, "bot")
		if err != nil || !containsID(audience, memberID) {
			t.Fatalf("expected %s in audience, got %v, %v", memberID, audience, err)
		}
	}
}

func containsID(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
