package group

import (
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func members(names ...string) []store.Bot {
	bots := []store.Bot{}
	for _, name := range names {
		bots = append(bots, store.Bot{ID: name, Name: name})
	}
	return bots
}

func TestMentionsMatchTheLongestMemberName(t *testing.T) {
	found, everyone := mentions("hey @Pricing Bot, check this", members("Pricing", "Pricing Bot"))

	if everyone || len(found) != 1 || found[0].Name != "Pricing Bot" {
		t.Fatalf("expected Pricing Bot, got %v", found)
	}
}

func TestMentionsIgnoreEmailAddressesAndPartialNames(t *testing.T) {
	found, _ := mentions("mail me at irfan@writer.dev or ask @writers", members("writer"))

	if len(found) != 0 {
		t.Fatalf("expected no mention, got %v", found)
	}
}

func TestEveryoneMentionReachesAllUnlessABotIsNamedEveryone(t *testing.T) {
	_, everyone := mentions("@everyone hi", members("writer"))
	found, named := mentions("@everyone hi", members("everyone", "writer"))

	if !everyone || named || len(found) != 1 {
		t.Fatalf("expected @everyone to address all, or the bot named everyone: %v %v %v", everyone, named, found)
	}
}

func TestNoMentionFollowsTheLastSpeakerElseTheFirstMember(t *testing.T) {
	team := members("writer", "researcher")

	following := route("and yearly?", team, "researcher")
	fresh := route("hello", team, "")
	gone := route("hello", team, "removed-bot")

	if len(following) != 1 || following[0].bot.ID != "researcher" || following[0].reason != reasonFollowUp {
		t.Fatalf("expected the researcher, got %v", following)
	}
	if len(fresh) != 1 || fresh[0].bot.ID != "writer" || fresh[0].reason != reasonFirst {
		t.Fatalf("expected the first member, got %v", fresh)
	}
	if len(gone) != 1 || gone[0].bot.ID != "writer" {
		t.Fatalf("expected the first member when the last speaker left, got %v", gone)
	}
}
