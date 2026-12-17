package session

import (
	"context"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

func TestEachTurnsCreditsAreSavedForItsBotAndGroup(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, events: []harness.Event{{Kind: harness.EventTurnCost, Cost: 0.38}}}
	test := newFixture(t, fake)
	chat := botChat(t, test)
	since := time.Now().Add(-time.Minute)

	if err := test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "group1", GroupName: "launch", Request: "hi"}, nil); err != nil {
		t.Fatalf("start: %v", err)
	}
	turnFinishes(t, test, chat.ID)
	sendAndWait(t, test, chat.ID, "and again")

	byBot, _ := test.store.SpendByBot(context.Background(), store.UnitCredits, "", since)
	byGroup, _ := test.store.SpendByGroup(context.Background(), store.UnitCredits, "", since)
	if len(byBot) != 1 || byBot[0].ID != chat.BotID || byBot[0].Amount != 0.76 {
		t.Fatalf("expected both turns on the bot, got %+v", byBot)
	}
	if len(byGroup) != 1 || byGroup[0].ID != "group1" || byGroup[0].Amount != 0.38 {
		t.Fatalf("expected only the group turn on the group, got %+v", byGroup)
	}
}
