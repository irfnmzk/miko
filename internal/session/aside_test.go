package session

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func assistantReplies(t *testing.T, test fixture, sessionID string) []api.Item {
	t.Helper()
	items, err := test.service.Items(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	replies := []api.Item{}
	for _, item := range items {
		if item.Kind == api.ItemMessage && item.Role == "assistant" && item.Text != "" {
			replies = append(replies, item)
		}
	}
	return replies
}

func TestAReplyInATurnAGroupStartedIsMarkedAsAside(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"(Posted in the group.)"}})
	chat := botChat(t, test)

	if err := test.service.StartOriginTurn(context.Background(), chat.ID, Origin{GroupID: "launch", StartedBy: "irfan"}, nil); err != nil {
		t.Fatalf("start: %v", err)
	}
	waitUntil(t, func() bool { return !test.service.IsRunning(chat.ID) && len(assistantReplies(t, test, chat.ID)) == 1 })

	replies := assistantReplies(t, test, chat.ID)
	if len(replies) != 1 || !replies[0].Aside {
		t.Fatalf("expected one aside reply, got %+v", replies)
	}
}

func TestAReplyToTheUserIsNotAside(t *testing.T) {
	test := newFixture(t, &fakeHarness{reply: []string{"Hello"}})
	chat := botChat(t, test)

	if _, err := test.service.SendMessage(context.Background(), chat.ID, api.SendMessageRequest{Text: "hi"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	waitUntil(t, func() bool { return !test.service.IsRunning(chat.ID) && len(assistantReplies(t, test, chat.ID)) == 1 })

	replies := assistantReplies(t, test, chat.ID)
	if len(replies) != 1 || replies[0].Aside {
		t.Fatalf("expected one plain reply, got %+v", replies)
	}
}
