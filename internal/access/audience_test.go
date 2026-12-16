package access

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type fixture struct {
	audience *Audience
	store    *store.Store
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()
	now := time.Now()
	for _, id := range []string{"irfan", "rina", "budi"} {
		database.CreateMember(ctx, store.Member{ID: id, Name: id, Role: store.RoleMember, CreatedAt: now, UpdatedAt: now})
	}
	database.CreateSession(ctx, store.Session{ID: "scout-chat", Location: "bot", CreatedAt: now, UpdatedAt: now})
	database.CreateBot(ctx, store.Bot{ID: "scout", OwnerID: "irfan", Name: "Scout", SessionID: "scout-chat", CreatedAt: now, UpdatedAt: now})
	database.CreateSession(ctx, store.Session{ID: "launch-chat", Location: "group", CreatedAt: now, UpdatedAt: now})
	group := store.Group{ID: "launch", OwnerID: "irfan", Name: "Launch", SessionID: "launch-chat", BotIDs: []string{"scout"}, PeopleIDs: []string{"irfan", "rina"}, CreatedAt: now, UpdatedAt: now}
	if err := database.CreateGroup(ctx, group); err != nil {
		t.Fatalf("create group: %v", err)
	}
	return fixture{audience: NewAudience(database), store: database}
}

func sorted(memberIDs []string) string {
	copied := append([]string{}, memberIDs...)
	sort.Strings(copied)
	return strings.Join(copied, ",")
}

func TestABotsOwnChatReachesOnlyItsOwner(t *testing.T) {
	test := newFixture(t)

	everyone, memberIDs := test.audience.Of(api.Event{Type: api.EventItemDelta, SessionID: "scout-chat"})

	if everyone || sorted(memberIDs) != "irfan" {
		t.Fatalf("expected only Irfan, got %v %v", everyone, memberIDs)
	}
}

func TestAGroupChatReachesEveryPersonInIt(t *testing.T) {
	test := newFixture(t)

	everyone, memberIDs := test.audience.Of(api.Event{Type: api.EventItemAdded, SessionID: "launch-chat"})

	if everyone || sorted(memberIDs) != "irfan,rina" {
		t.Fatalf("expected Irfan and Rina, got %v %v", everyone, memberIDs)
	}
}

func TestABotsRoutinesReachOnlyItsOwnerEvenInAGroup(t *testing.T) {
	test := newFixture(t)

	everyone, memberIDs := test.audience.Of(api.Event{Type: api.EventRoutinesChanged, BotID: "scout"})

	if everyone || sorted(memberIDs) != "irfan" {
		t.Fatalf("expected only Irfan, got %v %v", everyone, memberIDs)
	}
}

func TestAnUnknownSessionReachesNobody(t *testing.T) {
	test := newFixture(t)

	everyone, memberIDs := test.audience.Of(api.Event{Type: api.EventItemAdded, SessionID: "missing"})

	if everyone || len(memberIDs) != 0 {
		t.Fatalf("expected nobody, got %v %v", everyone, memberIDs)
	}
}

func TestABotsThreadsReachOnlyItsOwnerEvenInAGroup(t *testing.T) {
	test := newFixture(t)

	everyone, memberIDs := test.audience.Of(api.Event{Type: api.EventThreadsChanged, BotID: "scout"})

	if everyone || sorted(memberIDs) != "irfan" {
		t.Fatalf("expected only Irfan, got %v %v", everyone, memberIDs)
	}
}
