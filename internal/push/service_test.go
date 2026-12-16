package push

import (
	"context"
	"net/http"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func pendingApproval(sessionID string, text string) api.Event {
	item := api.Item{ID: "card", SessionID: sessionID, Kind: api.ItemApproval, Text: text, Card: &api.Card{State: api.CardPending, BotID: "scout"}}
	return api.Event{Type: api.EventItemAdded, SessionID: sessionID, Item: &item}
}

func TestAPendingCardPushesToTheMemberWithUrgency(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")

	test.service.OnPublished(pendingApproval("scout-chat", "Can I run make deploy?"), []string{"irfan"})

	got := test.next()
	if got.notice.Title != "Scout needs you" || got.notice.Body != "Can I run make deploy?" {
		t.Fatalf("notice = %+v", got.notice)
	}
	if got.notice.URL != "/bots/scout" || got.notice.Tag != "scout-chat" || got.urgency != "high" {
		t.Fatalf("notice = %+v, urgency %s", got.notice, got.urgency)
	}
}

func TestNoPushGoesToAMemberWhoIsWatching(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	test.watching["irfan"] = true

	test.service.OnPublished(pendingApproval("scout-chat", "Can I run make deploy?"), []string{"irfan"})

	test.expectNothing()
}

func TestASettledCardDoesNotPush(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	event := pendingApproval("scout-chat", "Can I run make deploy?")
	event.Item.Card.State = api.CardAllowed

	test.service.OnPublished(event, []string{"irfan"})

	test.expectNothing()
}

func TestARoutineResultPushesWithTheRoutineName(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	item := api.Item{ID: "result", SessionID: "scout-chat", Kind: api.ItemMessage, Role: "assistant", Routine: "Morning brief", Text: "Three PRs\nwait for review."}

	test.service.OnPublished(api.Event{Type: api.EventItemAdded, SessionID: "scout-chat", Item: &item}, []string{"irfan"})

	got := test.next()
	if got.notice.Title != "Scout · Morning brief" || got.notice.Body != "Three PRs wait for review." || got.urgency != "normal" {
		t.Fatalf("notice = %+v, urgency %s", got.notice, got.urgency)
	}
}

func TestAGroupMessagePushesToEveryoneButItsAuthor(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	rinaPhone := test.subscribe("rina")
	item := api.Item{ID: "hello", SessionID: "launch-chat", Kind: api.ItemMessage, Role: "user", MemberID: "irfan", Text: "Ship it today?"}

	test.service.OnPublished(api.Event{Type: api.EventItemAdded, SessionID: "launch-chat", Item: &item}, []string{"irfan", "rina"})

	got := test.next()
	if got.endpoint != rinaPhone.endpoint {
		t.Fatalf("push went to %s, want rina's phone", got.endpoint)
	}
	if got.notice.Title != "Launch" || got.notice.Body != "irfan: Ship it today?" || got.notice.URL != "/groups/launch" {
		t.Fatalf("notice = %+v", got.notice)
	}
	test.expectNothing()
}

func TestAFinishedTurnPushesTheReplyToWhoeverStartedIt(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	reply := store.Item{Text: "Done: the build is green."}
	finished := session.FinishedTurn{Session: store.Session{ID: "scout-chat", BotID: "scout"}, StartedBy: "irfan", Trigger: session.TriggerUser, LastReply: &reply}

	test.service.OnTurnFinished(context.Background(), finished)

	got := test.next()
	if got.notice.Title != "Scout" || got.notice.Body != "Done: the build is green." || got.notice.URL != "/bots/scout" {
		t.Fatalf("notice = %+v", got.notice)
	}
}

func TestAStoppedTurnDoesNotPush(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	reply := store.Item{Text: "Half done"}
	finished := session.FinishedTurn{Session: store.Session{ID: "scout-chat", BotID: "scout"}, StartedBy: "irfan", Trigger: session.TriggerUser, LastReply: &reply, Stopped: true}

	test.service.OnTurnFinished(context.Background(), finished)

	test.expectNothing()
}

func TestAGoneSubscriptionIsDeleted(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	test.setAnswer(http.StatusGone)

	if _, err := test.service.SendTest(context.Background(), "irfan"); err == nil {
		t.Fatal("test push to a gone subscription succeeded")
	}

	left, err := test.store.PushSubscriptionsOf(context.Background(), "irfan")
	if err != nil || len(left) != 0 {
		t.Fatalf("subscriptions left = %d, %v", len(left), err)
	}
}

func TestSigningOutADeviceRemovesItsSubscription(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")

	if err := test.store.DeleteAuthSession(context.Background(), "irfan-phone"); err != nil {
		t.Fatalf("sign out: %v", err)
	}

	left, err := test.store.PushSubscriptionsOf(context.Background(), "irfan")
	if err != nil || len(left) != 0 {
		t.Fatalf("subscriptions left = %d, %v", len(left), err)
	}
}

func TestOnlyBrowserPushServicesAreAccepted(t *testing.T) {
	test := newFixture(t)
	subscription := api.PushSubscription{Endpoint: "https://intranet.example.com/hook", Keys: api.PushSubscriptionKeys{P256DH: "x", Auth: "y"}}

	if err := test.service.Subscribe(context.Background(), "irfan", "irfan-phone", subscription); err == nil {
		t.Fatal("subscribed an address that is not a push service")
	}
}

func TestTheServerKeyStaysTheSameAcrossRestarts(t *testing.T) {
	test := newFixture(t)
	again, err := NewService(context.Background(), Options{Store: test.store})
	if err != nil {
		t.Fatalf("restart push: %v", err)
	}
	if again.PublicKey() != test.service.PublicKey() {
		t.Fatal("the public key changed after a restart")
	}
}
