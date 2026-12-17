package session

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type switchFixture struct {
	fixture
	other *fakeHarness
}

func newSwitchFixture(t *testing.T) switchFixture {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	kiro := &fakeHarness{reply: []string{"from kiro"}}
	other := &fakeHarness{id: "miko", reply: []string{"## Goal\nship the release"}}
	events := &eventLog{}
	service := NewService(Options{Store: database, Harnesses: []harness.Harness{kiro, other}, Publisher: events})
	kiro.listener = service.HandleHarnessEvent
	other.listener = service.HandleHarnessEvent
	return switchFixture{fixture: fixture{service: service, harness: kiro, events: events, store: database}, other: other}
}

func (test switchFixture) chatWithOneTurn(t *testing.T) api.Session {
	t.Helper()
	created := newChat(t, test.fixture, api.SelectionRequest{Harness: "kiro"})
	if _, err := test.service.SendMessage(context.Background(), created.ID, api.SendMessageRequest{Text: "hello"}); err != nil {
		t.Fatalf("send: %v", err)
	}
	turnFinishes(t, test.fixture, created.ID)
	return created
}

func TestSwitchingHarnessAfterMessagesContinuesOnTheNewHarness(t *testing.T) {
	test := newSwitchFixture(t)
	ctx := context.Background()
	created := test.chatWithOneTurn(t)

	if _, err := test.service.SetSelection(ctx, created.ID, api.SelectionRequest{Harness: "miko", Model: "default"}); err != nil {
		t.Fatalf("switch: %v", err)
	}
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "go on"})
	items := turnFinishes(t, test.fixture, created.ID)

	if test.other.newSessions != 1 || len(test.other.prompts) != 1 {
		t.Fatalf("expected one new session and prompt on the new harness, got %d and %d", test.other.newSessions, len(test.other.prompts))
	}
	notices := itemsOfKind(items, api.ItemNotice)
	if len(notices) != 1 || notices[0].Text != "Switched to Miko · Auto. It picks up from this chat." {
		t.Fatalf("expected one switch notice, got %+v", notices)
	}
	record, _ := test.store.Session(ctx, created.ID)
	if record.Harness != "miko" || record.HandoffPending {
		t.Fatalf("expected the chat on miko with its handoff done, got %+v", record)
	}
}

func TestSwitchingHarnessWhileAnsweringIsRefused(t *testing.T) {
	test := newSwitchFixture(t)
	ctx := context.Background()
	created := test.chatWithOneTurn(t)
	release := make(chan struct{})
	test.harness.mutex.Lock()
	test.harness.release = release
	test.harness.mutex.Unlock()
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "slow"})
	waitUntil(t, func() bool { return test.service.isRunning(created.ID) })

	_, err := test.service.SetSelection(ctx, created.ID, api.SelectionRequest{Harness: "miko", Model: "default"})
	close(release)

	if err == nil || !strings.Contains(err.Error(), "Wait for the answer to finish") {
		t.Fatalf("expected a refusal, got %v", err)
	}
}

func TestAShortChatIsHandedOverAsItsRecentMessages(t *testing.T) {
	test := newSwitchFixture(t)
	created := test.chatWithOneTurn(t)
	record, _ := test.store.Session(context.Background(), created.ID)

	handoff := test.service.switchHandoff(context.Background(), record, "")

	if !strings.Contains(handoff, "User: hello") || strings.Contains(handoff, summaryOpening) {
		t.Fatalf("expected the plain recent messages, got %q", handoff)
	}
}

func TestALongChatIsSummarizedByTheNewHarnessBeforeTheHandoff(t *testing.T) {
	test := newSwitchFixture(t)
	ctx := context.Background()
	created := test.chatWithOneTurn(t)
	for index := 0; index < 40; index++ {
		item := test.service.newItem(created.ID, store.ItemMessage)
		item.Role = store.RoleUser
		item.Text = strings.Repeat("long message ", 100)
		item.CreatedAt = item.CreatedAt.Add(time.Duration(index) * time.Second)
		test.store.AddItem(ctx, item)
	}
	test.service.SetSelection(ctx, created.ID, api.SelectionRequest{Harness: "miko", Model: "default"})
	record, _ := test.store.Session(ctx, created.ID)

	handoff := test.service.switchHandoff(ctx, record, "")

	if !strings.HasPrefix(handoff, summaryOpening) || !strings.Contains(handoff, "## Goal\nship the release") || !strings.Contains(handoff, recentOpening) {
		t.Fatalf("expected a summary then recent messages, got %q", handoff[:200])
	}
	if len(test.other.prompts) != 1 || !strings.Contains(test.other.prompts[0].Text, "checkpoint summary") {
		t.Fatalf("expected one summary request on the new harness")
	}
}
