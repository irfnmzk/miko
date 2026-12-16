package session

import (
	"context"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

func TestEachTurnsCreditsAreSavedForItsBotAndGroup(t *testing.T) {
	fake := &fakeHarness{reply: []string{"done"}, events: []harness.Event{{Kind: harness.EventTurnCost, Credits: 0.38}}}
	test := newFixture(t, fake)
	chat := botChat(t, test)
	since := time.Now().Add(-time.Minute)

	if err := test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "group1", GroupName: "launch", Request: "hi"}, nil); err != nil {
		t.Fatalf("start: %v", err)
	}
	turnFinishes(t, test, chat.ID)
	sendAndWait(t, test, chat.ID, "and again")

	byBot, _ := test.store.CreditsByBot(context.Background(), "", since)
	byGroup, _ := test.store.CreditsByGroup(context.Background(), "", since)
	if len(byBot) != 1 || byBot[0].ID != chat.BotID || byBot[0].Credits != 0.76 {
		t.Fatalf("expected both turns on the bot, got %+v", byBot)
	}
	if len(byGroup) != 1 || byGroup[0].ID != "group1" || byGroup[0].Credits != 0.38 {
		t.Fatalf("expected only the group turn on the group, got %+v", byGroup)
	}
}
