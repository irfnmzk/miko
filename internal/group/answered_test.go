package group

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (test fixture) queueBehindABusyWriter(t *testing.T, group api.Group, writer store.Bot, texts ...string) {
	t.Helper()
	test.harness.gate = make(chan struct{})
	test.send(t, group, "@writer first")
	waitFor(t, func() bool { return test.harness.promptCount() == 1 })
	for _, text := range texts {
		test.send(t, group, text)
	}
	close(test.harness.gate)
}

func TestTagsThatArriveWhileABotIsBusyAreAnsweredInOneTurn(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)

	test.queueBehindABusyWriter(t, group, writer, "@writer a", "@writer b", "@writer c")
	test.waitIdle(t, writer)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 2 || !strings.Contains(prompts[1], "@writer c") {
		t.Fatalf("expected one catch-up turn holding every waiting tag, got %d prompts", len(prompts))
	}
}

func TestATagThatArrivesDuringTheCatchUpTurnGetsItsOwnTurn(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	sentLate := false
	test.harness.onPrompt = func(_ string, prompt string) {
		if strings.Contains(prompt, "@writer b") && !sentLate {
			sentLate = true
			test.send(t, group, "@writer late")
		}
	}

	test.queueBehindABusyWriter(t, group, writer, "@writer a", "@writer b")
	test.waitIdle(t, writer)

	prompts := test.promptsOf(t, writer)
	if len(prompts) != 3 || !strings.Contains(prompts[2], "@writer late") {
		t.Fatalf("expected the late tag in a turn of its own, got %d prompts", len(prompts))
	}
}

func TestAFailedTurnLeavesTheWaitingTagsQueued(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	failed := false
	test.harness.failWhen = func(prompt string) bool {
		if strings.Contains(prompt, "@writer b") && !failed {
			failed = true
			return true
		}
		return false
	}

	test.queueBehindABusyWriter(t, group, writer, "@writer a", "@writer b")
	test.waitIdle(t, writer)

	if prompts := test.promptsOf(t, writer); len(prompts) != 3 {
		t.Fatalf("expected the second tag to run after the failed turn, got %d prompts", len(prompts))
	}
}

func TestOnlyMessagesTheCatchUpShowedCountAsAnswered(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	unseen := []store.Item{}
	for index := 0; index < 25; index++ {
		unseen = append(unseen, store.Item{ID: fmt.Sprintf("note-%02d", index), Kind: store.ItemMessage, Role: store.RoleUser, Text: "note"})
	}
	test.addGroup(t, writer, researcher)

	_, shown := test.groups.unseenSection(context.Background(), unseen)

	if len(shown) != packetMessages || contains(shown, "note-04") || !contains(shown, "note-24") {
		t.Fatalf("expected only the 20 newest messages counted as shown, got %v", shown)
	}
}

func TestATagWithFilesKeepsItsOwnTurn(t *testing.T) {
	withFiles := delivery{groupID: "launch", triggerItemID: "message", attachments: []api.Attachment{{ID: "file"}}}
	plain := delivery{groupID: "launch", triggerItemID: "message"}
	elsewhere := delivery{groupID: "other", triggerItemID: "message"}

	if wasAnswered(withFiles, "launch", []string{"message"}) {
		t.Fatal("a tag with files must keep its own turn")
	}
	if !wasAnswered(plain, "launch", []string{"message"}) || wasAnswered(elsewhere, "launch", []string{"message"}) {
		t.Fatal("expected only the shown tag in the same group to count as answered")
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

type groupEvents struct {
	mutex  sync.Mutex
	events []api.Event
}

func (recorder *groupEvents) Publish(event api.Event) {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	recorder.events = append(recorder.events, event)
}

func (recorder *groupEvents) lastWaiting(groupID string) []string {
	recorder.mutex.Lock()
	defer recorder.mutex.Unlock()
	for index := len(recorder.events) - 1; index >= 0; index-- {
		event := recorder.events[index]
		if event.Type == api.EventGroupChanged && event.GroupID == groupID && event.Group != nil {
			return event.Group.WaitingBotIDs
		}
	}
	return nil
}

func TestDroppingAnsweredTagsTellsTheAppTheBotIsFree(t *testing.T) {
	test := newFixture(t)
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	recorder := &groupEvents{}
	test.groups.options.Publisher = recorder
	test.harness.onPrompt = func(harnessSessionID string, _ string) {
		if test.botOfHarnessSession(t, harnessSessionID) == writer.ID {
			test.groups.SendToChat(context.Background(), writer.ID, group.ID, "done", nil)
		}
	}

	test.queueBehindABusyWriter(t, group, writer, "@writer a", "@writer b", "@writer c")
	test.waitIdle(t, writer)

	if waiting := recorder.lastWaiting(group.ID); len(waiting) != 0 {
		t.Fatalf("expected the last group update to show nobody waiting, got %v", waiting)
	}
}
