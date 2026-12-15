package session

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestACardInAGroupWakesTheBotWithAPointerBackToTheGroup(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	bot := botChat(t, test)
	group, _ := test.service.CreateGroupChat(context.Background(), t.TempDir(), "Launch")
	card, err := test.service.AskUser(context.Background(), CardRequest{ChatSessionID: group.ID, BotSessionID: bot.ID, BotID: "writer", Text: "Which plan?"})
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if len(test.service.WaitingItems(context.Background(), group.ID, "")) != 1 {
		t.Fatal("the group should need the user")
	}

	if _, err := test.service.AnswerCard(context.Background(), group.ID, card.ID, "Pro"); err != nil {
		t.Fatalf("answer: %v", err)
	}
	turnFinishes(t, test, bot.ID)

	fake.mutex.Lock()
	prompt := fake.prompts[len(fake.prompts)-1].Text
	fake.mutex.Unlock()
	if !strings.Contains(prompt, "They answered: Pro") || !strings.Contains(prompt, "in the group Launch") {
		t.Fatalf("expected the answer and the group in the prompt:\n%s", prompt)
	}
	if len(test.service.WaitingItems(context.Background(), group.ID, "")) != 0 {
		t.Fatal("an answered card should not need the user")
	}
}

func TestAnApprovalOnlyTakesAllowOrDeny(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	bot := botChat(t, test)
	card, _ := test.service.RequestApproval(context.Background(), CardRequest{ChatSessionID: bot.ID, BotSessionID: bot.ID, Text: "Delete the old backups"})

	_, maybe := test.service.AnswerCard(context.Background(), bot.ID, card.ID, "maybe")
	answered, denied := test.service.AnswerCard(context.Background(), bot.ID, card.ID, "deny")
	turnFinishes(t, test, bot.ID)

	if maybe == nil || denied != nil || APIItem(answered).Card.State != api.CardDenied {
		t.Fatalf("expected maybe refused and deny saved: %v %v", maybe, denied)
	}
}

func TestQueuedContinuationsRunInOrder(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}, release: make(chan struct{})}
	test := newFixture(t, fake)
	bot := botChat(t, test)
	test.service.SendMessage(context.Background(), bot.ID, api.SendMessageRequest{Text: "busy"})
	waitUntil(t, func() bool { return len(fake.promptTexts()) == 1 })

	test.service.ContinueLater(context.Background(), bot.ID, "first", "first note")
	test.service.ContinueLater(context.Background(), bot.ID, "second", "second note")
	close(fake.release)
	waitUntil(t, func() bool { return len(fake.promptTexts()) == 3 })
	turnFinishes(t, test, bot.ID)

	texts := fake.promptTexts()
	if !strings.Contains(texts[1], "first note") || !strings.Contains(texts[2], "second note") {
		t.Fatalf("expected both continuations in order, got %q", texts)
	}
}

func (fake *fakeHarness) promptTexts() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	texts := []string{}
	for _, prompt := range fake.prompts {
		texts = append(texts, prompt.Text)
	}
	return texts
}
