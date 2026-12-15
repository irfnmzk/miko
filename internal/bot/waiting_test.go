package bot

import (
	"context"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func TestABotListsWhatItWaitsForInItsChatAndItsGroups(t *testing.T) {
	test := newFixture(t)
	writer := createNamedBot(t, test, "Writer")
	other := createNamedBot(t, test, "Tester")
	chat, err := test.sessions.CreateGroupChat(context.Background(), t.TempDir(), "Launch")
	if err != nil {
		t.Fatalf("group chat: %v", err)
	}
	group := store.Group{ID: "launch", Name: "Launch", SessionID: chat.ID, BotIDs: []string{writer.ID, other.ID}, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := test.store.CreateGroup(context.Background(), group); err != nil {
		t.Fatalf("create group: %v", err)
	}
	approval, _ := test.sessions.RequestApproval(context.Background(), session.CardRequest{ChatSessionID: writer.SessionID, BotSessionID: writer.SessionID, BotID: writer.ID, Text: "Push to main"})
	question, _ := test.sessions.AskUser(context.Background(), session.CardRequest{ChatSessionID: chat.ID, BotSessionID: writer.SessionID, BotID: writer.ID, Text: "Which plan?"})
	test.sessions.AskUser(context.Background(), session.CardRequest{ChatSessionID: chat.ID, BotSessionID: other.SessionID, BotID: other.ID, Text: "Reboot now?"})

	listed, err := test.bots.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	var waiting []api.WaitingItem
	for _, bot := range listed {
		if bot.ID == writer.ID {
			waiting = bot.Waiting
			if !bot.NeedsYou {
				t.Fatal("expected the writer to need the user")
			}
		}
	}
	expected := []api.WaitingItem{
		{ItemID: approval.ID, SessionID: writer.SessionID, Kind: api.ItemApproval, Text: "Push to main"},
		{ItemID: question.ID, SessionID: chat.ID, GroupID: "launch", GroupName: "Launch", Kind: api.ItemQuestion, Text: "Which plan?"},
	}
	if len(waiting) != len(expected) || waiting[0] != expected[0] || waiting[1] != expected[1] {
		t.Fatalf("expected %+v, got %+v", expected, waiting)
	}
}
