package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func TestATurnIsRefusedOnceItsPayerIsOverTheirCredits(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	refused := problem.New("this month's spending limit is used up.")
	test.service.options.CheckSpend = func(_ context.Context, memberID string, _ string) error {
		if memberID == "rina" {
			return refused
		}
		return nil
	}
	chat := botChat(t, test)

	err := test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "launch", StartedBy: "rina"}, nil)

	if !errors.Is(err, refused) {
		t.Fatalf("expected the limit to refuse Rina's turn, got %v", err)
	}
	if test.service.IsRunning(chat.ID) {
		t.Fatal("expected no turn to start")
	}
}

func TestAGroupTurnIsChargedToWhoeverStartedIt(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, events: []harness.Event{{Kind: harness.EventTurnCost, Cost: 0.5}}}
	test := newFixture(t, fake)
	chat := botChatOf(t, test, "irfan")
	since := time.Now().Add(-time.Minute)

	test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "launch", StartedBy: "rina"}, nil)
	turnFinishes(t, test, chat.ID)
	sendAndWait(t, test, chat.ID, "and mine")

	rina, _ := test.store.SpendByBot(context.Background(), store.UnitCredits, "rina", since)
	irfan, _ := test.store.SpendByBot(context.Background(), store.UnitCredits, "irfan", since)
	if len(rina) != 1 || rina[0].Amount != 0.5 || len(irfan) != 1 || irfan[0].Amount != 0.5 {
		t.Fatalf("expected one turn each, got rina %+v and irfan %+v", rina, irfan)
	}
}

func TestATurnStartedBySomeoneElseIsAGuestTurn(t *testing.T) {
	release := make(chan struct{})
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}, release: release})
	chat := botChatOf(t, test, "irfan")

	test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "launch", StartedBy: "rina"}, nil)
	waitUntil(t, func() bool { return test.service.StartedBy(chat.ID) == "rina" })
	guest := test.service.IsGuestTurn(context.Background(), chat.ID)
	close(release)
	turnFinishes(t, test, chat.ID)

	if !guest {
		t.Fatal("expected Rina's turn on Irfan's bot to be a guest turn")
	}
}

func botChatOf(t *testing.T, test fixture, ownerID string) store.Session {
	t.Helper()
	chat, err := test.service.CreateBotChat(context.Background(), t.TempDir(), "Bot", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create bot chat: %v", err)
	}
	botID := "bot-" + chat.ID
	if err := test.store.CreateBot(context.Background(), store.Bot{ID: botID, OwnerID: ownerID, Name: "Bot", SessionID: chat.ID}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	chat.BotID = botID
	return chat
}

func TestThePayerHearsWhenATurnCostThemCredits(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, events: []harness.Event{{Kind: harness.EventTurnCost, Cost: 0.5}}}
	test := newFixture(t, fake)
	charged := make(chan string, 1)
	test.service.options.Charged = func(memberID string) { charged <- memberID }
	chat := botChatOf(t, test, "irfan")

	test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "launch", StartedBy: "rina"}, nil)
	turnFinishes(t, test, chat.ID)

	select {
	case memberID := <-charged:
		if memberID != "rina" {
			t.Fatalf("expected Rina told, got %q", memberID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected the payer to be told")
	}
}
