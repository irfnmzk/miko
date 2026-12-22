package session

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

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

func TestAnotherMemberWritingDoesNotSkipAnInitiatorsCard(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"ok"}})
	ctx := context.Background()
	now := time.Now()
	owner := store.Member{ID: "owner", Role: store.RoleOwner, CreatedAt: now, UpdatedAt: now}
	initiator := store.Member{ID: "initiator", Role: store.RoleMember, CreatedAt: now, UpdatedAt: now}
	other := store.Member{ID: "other", Role: store.RoleMember, CreatedAt: now, UpdatedAt: now}
	for _, person := range []store.Member{owner, initiator, other} {
		if err := test.store.CreateMember(ctx, person); err != nil {
			t.Fatalf("create member: %v", err)
		}
	}
	chat := newChat(t, test, api.SelectionRequest{})
	if err := test.store.CreateBot(ctx, store.Bot{ID: "shared-bot", OwnerID: owner.ID, Name: "Shared bot", SessionID: chat.ID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	card, err := test.service.RequestApproval(member.WithCurrent(ctx, initiator), CardRequest{ChatSessionID: chat.ID, BotSessionID: chat.ID, BotID: "shared-bot", InitiatorID: initiator.ID, Text: "Send the invoice"})
	if err != nil {
		t.Fatalf("request approval: %v", err)
	}

	if _, err := test.service.SendMessage(member.WithCurrent(ctx, other), chat.ID, api.SendMessageRequest{Text: "Keep working"}); err != nil {
		t.Fatalf("send member message: %v", err)
	}
	turnFinishes(t, test, chat.ID)

	stored, err := test.store.Item(ctx, card.ID)
	if err != nil {
		t.Fatalf("read card: %v", err)
	}
	if state := decodeCard(stored.Payload).State; state != api.CardPending {
		t.Fatalf("expected another member to leave the card pending, got %q", state)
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
