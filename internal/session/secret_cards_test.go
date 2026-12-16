package session

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestASecretCardWaitsForTheUserAndItsAnswerWakesTheBot(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	bot := botChat(t, test)
	card, err := test.service.AddSecretCard(context.Background(), SecretCardRequest{
		ChatSessionID: bot.ID,
		BotSessionID:  bot.ID,
		Text:          "Use github?",
		Card:          api.SecretCard{BotID: bot.BotID, Action: api.SecretCardUse, Secret: "github", Kind: api.SecretUseEnv},
	})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if waiting := test.service.WaitingItems(context.Background(), bot.ID, bot.BotID); len(waiting) != 1 || waiting[0].Kind != api.ItemSecret {
		t.Fatalf("expected the card to need the user, got %+v", waiting)
	}

	settled, err := test.service.SettleSecretCard(context.Background(), card.ID, api.SecretCardApproved, "The user allowed you to use the secret github.")
	if err != nil {
		t.Fatalf("settle: %v", err)
	}
	turnFinishes(t, test, bot.ID)
	_, again := test.service.SettleSecretCard(context.Background(), card.ID, api.SecretCardRejected, "no")

	if APIItem(settled).Secret.State != api.SecretCardApproved || again != ErrCardAnswered {
		t.Fatalf("expected the card approved once, got %+v, %v", APIItem(settled).Secret, again)
	}
	texts := fake.promptTexts()
	if len(texts) == 0 || !strings.Contains(texts[len(texts)-1], "allowed you to use the secret github") {
		t.Fatalf("expected the bot woken with the note, got %q", texts)
	}
}
