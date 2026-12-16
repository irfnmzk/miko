package store

import (
	"context"
	"testing"
	"time"
)

func TestDeletingASectionMovesItsChatsOutOfIt(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	store.CreateMember(ctx, Member{ID: "ada", Name: "Ada", Role: RoleOwner, CreatedAt: moment, UpdatedAt: moment})
	store.CreateSection(ctx, Section{ID: "website", OwnerID: "ada", Name: "Website", CreatedAt: moment})
	store.CreateSession(ctx, Session{ID: "bot-chat", Location: "bot", Cwd: "/tmp/bot", CreatedAt: moment, UpdatedAt: moment})
	store.CreateSession(ctx, Session{ID: "group-chat", Location: "group", Cwd: "/tmp/group", CreatedAt: moment, UpdatedAt: moment})
	if err := store.CreateBot(ctx, Bot{ID: "scout", Name: "Scout", SessionID: "bot-chat", SectionID: "website", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if err := store.CreateGroup(ctx, Group{ID: "launch", OwnerID: "ada", PeopleIDs: []string{"ada"}, Name: "Launch", SessionID: "group-chat", SectionID: "website", Pinned: true, CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create group: %v", err)
	}

	if err := store.DeleteSection(ctx, "website"); err != nil {
		t.Fatalf("delete section: %v", err)
	}

	bot, _ := store.Bot(ctx, "scout")
	group, _ := store.GroupFor(ctx, "launch", "ada")
	sections, _ := store.Sections(ctx, "ada")
	if bot.SectionID != "" || group.SectionID != "" || !group.Pinned || len(sections) != 0 {
		t.Fatalf("expected chats out of the deleted section, got bot %+v group %+v sections %+v", bot, group, sections)
	}
}

func TestSectionsAreListedInTheOrderTheyWereMade(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	store.CreateSection(ctx, Section{ID: "later", Name: "Home lab", CreatedAt: start.Add(time.Minute)})
	store.CreateSection(ctx, Section{ID: "first", Name: "Website", CreatedAt: start})
	store.RenameSection(ctx, "first", "Site")

	sections, err := store.Sections(ctx, "")
	if err != nil {
		t.Fatalf("list sections: %v", err)
	}

	if len(sections) != 2 || sections[0].Name != "Site" || sections[1].ID != "later" {
		t.Fatalf("unexpected sections %+v", sections)
	}
}
