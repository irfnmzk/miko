package group

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestAGroupCanBePinnedAndMovedIntoASection(t *testing.T) {
	test := newFixture(t)
	created := test.addGroup(t, test.addBot(t, "Writer"), test.addBot(t, "Editor"))
	ctx := context.Background()
	test.store.CreateSection(ctx, store.Section{ID: "website", Name: "Website"})
	section := "website"
	pinned := true

	updated, err := test.groups.Update(ctx, created.ID, api.UpdateGroupRequest{SectionID: &section, Pinned: &pinned})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if updated.SectionID != "website" || !updated.Pinned || updated.Name != "launch" {
		t.Fatalf("expected a pinned group in website, got %+v", updated)
	}
}

func TestAGroupCannotMoveIntoAMissingSection(t *testing.T) {
	test := newFixture(t)
	created := test.addGroup(t, test.addBot(t, "Writer"), test.addBot(t, "Editor"))
	missing := "gone"

	_, err := test.groups.Update(context.Background(), created.ID, api.UpdateGroupRequest{SectionID: &missing})

	if err == nil {
		t.Fatal("expected a missing section to be refused")
	}
}

func TestAGroupWithoutANameIsNamedAfterItsBots(t *testing.T) {
	test := newFixture(t)
	writer := test.addBot(t, "Writer")
	editor := test.addBot(t, "Editor")

	created, err := test.groups.Create(context.Background(), api.CreateGroupRequest{BotIDs: []string{writer.ID, editor.ID}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if created.Name != "Writer, Editor" {
		t.Fatalf("expected the members' names, got %q", created.Name)
	}
}
