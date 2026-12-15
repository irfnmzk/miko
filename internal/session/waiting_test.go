package session

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestOnlyOpenCardsOfTheAskingBotAreWaiting(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	bot := botChat(t, test)
	group, _ := test.service.CreateGroupChat(context.Background(), t.TempDir(), "Launch")
	question, _ := test.service.AskUser(context.Background(), CardRequest{ChatSessionID: group.ID, BotSessionID: bot.ID, BotID: "writer", Text: "Which plan?"})
	test.service.RequestApproval(context.Background(), CardRequest{ChatSessionID: group.ID, BotSessionID: bot.ID, BotID: "tester", Text: "Reboot the box"})
	answered, _ := test.service.AskUser(context.Background(), CardRequest{ChatSessionID: group.ID, BotSessionID: bot.ID, BotID: "writer", Text: "Which day?"})
	if _, err := test.service.AnswerCard(context.Background(), group.ID, answered.ID, "Monday"); err != nil {
		t.Fatalf("answer: %v", err)
	}
	turnFinishes(t, test, bot.ID)

	waiting := test.service.WaitingItems(context.Background(), group.ID, "writer")

	expected := []api.WaitingItem{{ItemID: question.ID, SessionID: group.ID, Kind: api.ItemQuestion, Text: "Which plan?"}}
	if len(waiting) != 1 || waiting[0] != expected[0] {
		t.Fatalf("expected only the open question of the writer, got %+v", waiting)
	}
	if len(test.service.WaitingItems(context.Background(), group.ID, "")) != 2 {
		t.Fatal("expected both open cards of the group")
	}
}
