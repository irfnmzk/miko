package push

import (
	"context"
	"net/http"
	"testing"
	"time"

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
	if len(test.windows) != 0 {
		t.Fatal("a notice reached the windows of a member who is watching")
	}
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

func mainChatReply(trigger string, text string, at time.Time) session.FinishedTurn {
	reply := store.Item{Text: text, CreatedAt: at}
	return session.FinishedTurn{Session: store.Session{ID: "scout-chat", BotID: "scout"}, Trigger: trigger, LastReply: &reply}
}

func TestAMainChatReplyPushesWhateverStartedTheTurn(t *testing.T) {
	for _, trigger := range []string{session.TriggerUser, session.TriggerCardAnswered, "updates from your tasks, threads and runs"} {
		test := newFixture(t)
		test.subscribe("irfan")

		test.service.OnTurnFinished(context.Background(), mainChatReply(trigger, "Done: the build is green.", time.Now()))

		got := test.next()
		if got.notice.Title != "Scout" || got.notice.Body != "Done: the build is green." || got.notice.URL != "/bots/scout" {
			t.Fatalf("%s: notice = %+v", trigger, got.notice)
		}
	}
}

func TestAMainChatReplyPushesToEveryoneTheBotIsSharedWith(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	test.subscribe("rina")
	if err := test.store.SetBotShares(context.Background(), "scout", []string{"rina"}, false); err != nil {
		t.Fatalf("share scout: %v", err)
	}

	test.service.OnTurnFinished(context.Background(), mainChatReply(session.TriggerUser, "Done", time.Now()))

	reached := map[string]bool{test.next().endpoint: true, test.next().endpoint: true}
	if len(reached) != 2 {
		t.Fatalf("reached %v, want irfan and rina", reached)
	}
}

func TestAReplyInsideATaskDoesNotPush(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	finished := mainChatReply(session.TriggerUser, "Opened the pull request.", time.Now())
	finished.Session.ID = "scout-thread"

	test.service.OnTurnFinished(context.Background(), finished)

	test.expectNothing()
}

func TestATurnThatEndsOnACardPushesOnlyTheCard(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	replyStarted := time.Now().Add(-time.Second)

	test.service.OnPublished(pendingApproval("scout-chat", "Allow deploy?"), []string{"irfan"})
	test.service.OnTurnFinished(context.Background(), mainChatReply(session.TriggerUser, "I need your OK first.", replyStarted))

	if got := test.next(); got.notice.Title != "Scout needs you" {
		t.Fatalf("notice = %+v", got.notice)
	}
	test.expectNothing()
}

func TestAReplyWrittenAfterACardStillPushes(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")

	test.service.OnPublished(pendingApproval("scout-chat", "Allow deploy?"), []string{"irfan"})
	test.next()
	test.service.OnTurnFinished(context.Background(), mainChatReply(session.TriggerCardAnswered, "Deployed.", time.Now().Add(time.Second)))

	if got := test.next(); got.notice.Body != "Deployed." {
		t.Fatalf("notice = %+v", got.notice)
	}
}

func TestACardInsideATaskOpensThatTask(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")

	test.service.OnPublished(pendingApproval("scout-thread", "Allow push?"), []string{"irfan"})

	got := test.next()
	if got.notice.URL != "/bots/scout/threads/release-thread" || got.notice.Tag != "scout-thread" {
		t.Fatalf("notice = %+v", got.notice)
	}
}

func TestANoticeAlsoReachesTheMembersOpenWindows(t *testing.T) {
	test := newFixture(t)

	test.service.OnTurnFinished(context.Background(), mainChatReply(session.TriggerUser, "Done", time.Now()))

	select {
	case got := <-test.windows:
		if got.memberID != "irfan" || got.notice.URL != "/bots/scout" {
			t.Fatalf("window notice = %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("no notice reached the open windows")
	}
}

func TestAStoppedTurnDoesNotPush(t *testing.T) {
	test := newFixture(t)
	test.subscribe("irfan")
	finished := mainChatReply(session.TriggerUser, "Half done", time.Now())
	finished.Stopped = true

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
