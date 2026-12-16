package group

import (
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestOnlyABotsOwnerCanAddItToAGroup(t *testing.T) {
	test := newFixture(t)
	rina := signedInAs(t, test.store, "rina")
	writer := test.addBot(t, "Writer")
	scout := test.addBotOf(t, "rina", "Scout")

	_, err := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{writer.ID, scout.ID}, PeopleIDs: []string{"rina"}})
	if err == nil {
		t.Fatal("expected Ada to be refused Rina's bot")
	}

	group, err := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{writer.ID}, PeopleIDs: []string{"rina"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	added, err := test.groups.Update(rina, group.ID, api.UpdateGroupRequest{BotIDs: []string{writer.ID, scout.ID}})
	if err != nil {
		t.Fatalf("expected Rina to add her own bot: %v", err)
	}
	if len(added.BotIDs) != 2 || len(added.PeopleIDs) != 2 {
		t.Fatalf("expected two bots and two people, got %+v", added)
	}
}

func TestSomeoneOutsideAGroupCannotSeeOrWriteToIt(t *testing.T) {
	test := newFixture(t)
	rina := signedInAs(t, test.store, "rina")
	group := test.addGroup(t, test.addBot(t, "Writer"), test.addBot(t, "Editor"))

	listed, _ := test.groups.List(rina)
	_, sendErr := test.groups.SendMessage(rina, group.ID, api.SendMessageRequest{Text: "hello"})

	if len(listed) != 0 || sendErr == nil {
		t.Fatalf("expected the group hidden from Rina, got %+v and %v", listed, sendErr)
	}
}

func TestLeavingAGroupTakesYourBotsWithYou(t *testing.T) {
	test := newFixture(t)
	rina := signedInAs(t, test.store, "rina")
	writer := test.addBot(t, "Writer")
	scout := test.addBotOf(t, "rina", "Scout")
	group, _ := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{writer.ID}, PeopleIDs: []string{"rina"}})
	test.groups.Update(rina, group.ID, api.UpdateGroupRequest{BotIDs: []string{writer.ID, scout.ID}})

	if _, err := test.groups.Update(rina, group.ID, api.UpdateGroupRequest{PeopleIDs: []string{"ada"}}); err != nil {
		t.Fatalf("leave: %v", err)
	}

	record, _ := test.store.Group(test.ctx, group.ID)
	if record.HasMember(scout.ID) || record.HasPerson("rina") || !record.HasMember(writer.ID) {
		t.Fatalf("expected Rina and her bot gone, got %+v", record)
	}
}

func TestOnlyTheGroupsMakerDeletesIt(t *testing.T) {
	test := newFixture(t)
	rina := signedInAs(t, test.store, "rina")
	group, _ := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{test.addBot(t, "Writer").ID}, PeopleIDs: []string{"rina"}})

	if err := test.groups.Delete(rina, group.ID); err == nil {
		t.Fatal("expected Rina to be refused")
	}
	if err := test.groups.Delete(test.ctx, group.ID); err != nil {
		t.Fatalf("expected Ada to delete it: %v", err)
	}
}

func TestABotHearsWhoWroteAndWhenTheyAreNotItsOwner(t *testing.T) {
	test := newFixture(t)
	rina := signedInAs(t, test.store, "rina")
	writer := test.addBot(t, "Writer")
	group, _ := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{writer.ID}, PeopleIDs: []string{"rina"}})

	if _, err := test.groups.SendMessage(rina, group.ID, api.SendMessageRequest{Text: "@writer draft the post"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	test.waitIdle(t, writer)

	prompts := test.promptsOf(t, writer)
	if len(prompts) == 0 {
		t.Fatal("expected the writer to be prompted")
	}
	prompt := prompts[len(prompts)-1]
	if !strings.Contains(prompt, "Rina addressed you") || !strings.Contains(prompt, "not the one you work for") || !strings.Contains(prompt, "Ada (a person, the one you work for)") {
		t.Fatalf("expected Rina named as a guest:\n%s", prompt)
	}
}

func TestAGroupPassesToAnotherPersonWhenItsMakerIsRemoved(t *testing.T) {
	test := newFixture(t)
	signedInAs(t, test.store, "rina")
	group, _ := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{test.addBot(t, "Writer").ID}, PeopleIDs: []string{"rina"}})

	if err := test.groups.LeaveAll(test.ctx, "ada"); err != nil {
		t.Fatalf("leave all: %v", err)
	}

	record, _ := test.store.Group(test.ctx, group.ID)
	if record.OwnerID != "rina" {
		t.Fatalf("expected Rina to own the group now, got %q", record.OwnerID)
	}
}

func TestAGroupOfTwoPeopleAndNoBotsCanBeCreated(t *testing.T) {
	test := newFixture(t)
	signedInAs(t, test.store, "rina")

	group, err := test.groups.Create(test.ctx, api.CreateGroupRequest{PeopleIDs: []string{"rina"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	test.send(t, group, "hi Rina")

	if len(group.BotIDs) != 0 || len(group.PeopleIDs) != 2 || group.Name != "Rina" {
		t.Fatalf("expected a people-only group named after Rina, got %+v", group)
	}
}

func TestRemovingTheLastBotKeepsTheGroup(t *testing.T) {
	test := newFixture(t)
	signedInAs(t, test.store, "rina")
	writer := test.addBot(t, "Writer")
	group, err := test.groups.Create(test.ctx, api.CreateGroupRequest{Name: "launch", BotIDs: []string{writer.ID}, PeopleIDs: []string{"rina"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	updated, err := test.groups.Update(test.ctx, group.ID, api.UpdateGroupRequest{BotIDs: []string{}})

	if err != nil || len(updated.BotIDs) != 0 || updated.ID != group.ID {
		t.Fatalf("expected the group kept without bots, got %+v, %v", updated, err)
	}
}
