package bot

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/group"
	"github.com/irfnmzk/miko/internal/store"
)

func newGroupTaskFixture(t *testing.T) (fixture, store.Group, api.Bot, api.Bot) {
	t.Helper()
	test := newThreadFixture(t)
	test.bots.options.Groups = group.NewService(group.Options{Store: test.store, Sessions: test.sessions, Publisher: nopPublisher{}, Root: filepath.Join(t.TempDir(), "groups")})
	lead := createBot(t, test)
	scout, err := test.bots.Create(context.Background(), api.CreateBotRequest{Name: "Scout"})
	if err != nil {
		t.Fatalf("create scout: %v", err)
	}
	waitIdle(t, test, scout.SessionID)
	ctx := context.Background()
	chat, err := test.sessions.CreateGroupChat(ctx, t.TempDir(), "Launch")
	if err != nil {
		t.Fatalf("group chat: %v", err)
	}
	record := store.Group{ID: "g1", Name: "Launch", SessionID: chat.ID, BotIDs: []string{lead.ID, scout.ID}, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := test.store.CreateGroup(ctx, record); err != nil {
		t.Fatalf("create group: %v", err)
	}
	return test, record, lead, scout
}

func TestABotAddsATaskToItsGroupsListWhereNobodyHasItYet(t *testing.T) {
	test, record, lead, _ := newGroupTaskFixture(t)

	added, err := callTool(t, test, lead.ID, "add_task", map[string]any{"title": "Pricing research", "group": "launch"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	listed, _ := callTool(t, test, lead.ID, "list_tasks", map[string]any{"group": "Launch"})

	if !strings.Contains(added.Text, "to the list of Launch") || !strings.Contains(listed.Text, "Pricing research](task:") || !strings.Contains(listed.Text, "nobody has it") {
		t.Fatalf("unexpected replies %q and %q", added.Text, listed.Text)
	}
	tasks, _ := test.store.GroupTasks(context.Background(), record.ID, 10)
	if len(tasks) != 1 || tasks[0].BotID != "" {
		t.Fatalf("expected one untaken group task, got %+v", tasks)
	}
}

func TestABotTakesAGroupTaskWithStartThreadAndASecondBotIsRefused(t *testing.T) {
	test, record, lead, scout := newGroupTaskFixture(t)
	ctx := context.Background()
	task, _ := test.bots.options.Threads.AddGroupTask(ctx, record.ID, "Pricing research", "")

	taken, err := callTool(t, test, scout.ID, "start_thread", map[string]any{"task": task.ID, "request": "Compare five apps."})
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	_, refused := callTool(t, test, lead.ID, "start_thread", map[string]any{"task": task.ID, "request": "Me too."})

	if !strings.Contains(taken.Text, "the thread posts its result in the group") {
		t.Fatalf("unexpected reply %q", taken.Text)
	}
	if refused == nil || !strings.Contains(refused.Error(), "Scout already has that task") {
		t.Fatalf("expected the second bot refused, got %v", refused)
	}
	stored, _ := test.store.BotTask(ctx, task.ID)
	threads, _ := test.store.ThreadsOfBot(ctx, scout.ID)
	if stored.BotID != scout.ID || len(threads) != 1 {
		t.Fatalf("expected Scout's thread on the task, got %+v and %d threads", stored, len(threads))
	}
	waitIdle(t, test, threads[0].SessionID)
}

func TestAGroupTaskThreadReportsItsStatusInTheGroup(t *testing.T) {
	test, record, _, scout := newGroupTaskFixture(t)
	ctx := context.Background()
	task, _ := test.bots.options.Threads.AddGroupTask(ctx, record.ID, "Pricing research", "")
	callTool(t, test, scout.ID, "start_thread", map[string]any{"task": task.ID, "request": "Compare five apps."})
	threads, _ := test.store.ThreadsOfBot(ctx, scout.ID)
	waitIdle(t, test, threads[0].SessionID)

	if _, err := callAs(t, test, toolOwner{botID: scout.ID, threadID: threads[0].ID}, "update_task", map[string]any{"status": "review", "summary": "Found three options."}); err != nil {
		t.Fatalf("review: %v", err)
	}

	noticed := false
	for _, item := range items(t, test, record.SessionID) {
		noticed = noticed || (item.Kind == api.ItemNotice && strings.Contains(item.Text, "Pricing research](task:"+task.ID+") is now Ready"))
	}
	if !noticed {
		t.Fatal("expected a status line in the group")
	}
}

func TestANewSessionListsTheOpenTasksOfTheBotsGroups(t *testing.T) {
	test, record, lead, _ := newGroupTaskFixture(t)
	test.bots.options.Threads.AddGroupTask(context.Background(), record.ID, "Pricing research", "")
	startNewSession(test, lead.ID)

	sendMessage(t, test, lead.SessionID, "hi")

	prompt := test.harness.lastPrompt()
	if !strings.Contains(prompt, "Open tasks of the group Launch (id g1):\n- [Pricing research](task:") || !strings.Contains(prompt, "nobody has it") {
		t.Fatalf("expected the group's tasks in the session block:\n%s", prompt)
	}
}
