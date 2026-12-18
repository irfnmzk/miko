package thread

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (test fixture) addGroup(t *testing.T, botIDs ...string) store.Group {
	t.Helper()
	ctx := context.Background()
	chat, err := test.sessions.CreateBotChat(ctx, t.TempDir(), "Launch", api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create group chat: %v", err)
	}
	group := store.Group{ID: "g1", OwnerID: "irfan", Name: "Launch", SessionID: chat.ID, BotIDs: botIDs, CreatedAt: *test.now, UpdatedAt: *test.now}
	if err := test.store.CreateGroup(ctx, group); err != nil {
		t.Fatalf("create group: %v", err)
	}
	return group
}

func (test fixture) addOtherBot(t *testing.T, id string, name string) store.Bot {
	t.Helper()
	ctx := context.Background()
	chat, err := test.sessions.CreateBotChat(ctx, t.TempDir(), name, api.SelectionRequest{})
	if err != nil {
		t.Fatalf("create chat: %v", err)
	}
	bot := store.Bot{ID: id, OwnerID: "irfan", Name: name, SessionID: chat.ID, CreatedAt: *test.now, UpdatedAt: *test.now}
	if err := test.store.CreateBot(ctx, bot); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	return bot
}

func TestAGroupTaskStartsOnTheGroupsListWithNobodyOnIt(t *testing.T) {
	test := newFixture(t)
	group := test.addGroup(t, test.bot.ID)

	task, err := test.service.AddGroupTask(context.Background(), group.ID, "Pricing research", "Compare 5 apps")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	listed, _ := test.service.GroupTasks(context.Background(), group.ID)
	if len(listed) != 1 || listed[0].ID != task.ID || listed[0].BotID != "" || listed[0].GroupName != "Launch" || listed[0].State != api.TaskTodo {
		t.Fatalf("unexpected group list %+v", listed)
	}
	if own, _ := test.service.Tasks(context.Background(), test.bot.ID); len(own) != 0 {
		t.Fatalf("an untaken group task must stay off the bot's list, got %+v", own)
	}
}

func TestTakingAGroupTaskStartsTheTakersThreadAndOnlyOneBotHasIt(t *testing.T) {
	test := newFixture(t)
	other := test.addOtherBot(t, "scout", "Scout")
	group := test.addGroup(t, test.bot.ID, other.ID)
	ctx := context.Background()
	task, _ := test.service.AddGroupTask(ctx, group.ID, "Pricing research", "Compare 5 apps")

	started, err := test.service.Take(ctx, task.ID, test.bot.ID, "", "irfan")
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	_, second := test.service.Take(ctx, task.ID, other.ID, "", "irfan")

	if second == nil || !strings.Contains(second.Error(), "Dev already has that task") {
		t.Fatalf("expected the second take refused, got %v", second)
	}
	if started.BotID != test.bot.ID {
		t.Fatalf("expected the taker's thread, got %+v", started)
	}
	if len(test.harness.promptsContaining("This task is on the list of the group \"Launch\"")) == 0 {
		t.Fatal("expected the group named in the thread's request")
	}
	test.waitFinished(t, started.SessionID)
	for _, fresh := range []bool{true, false} {
		if block := test.service.PromptBlock(ctx, started, fresh); !strings.Contains(block, `group "Launch" (id g1)`) || !strings.Contains(block, "Hand off there with send_to_chat in one or two plain sentences") || !strings.Contains(block, "(task:"+task.ID+")") {
			t.Fatalf("expected the thread told to hand off in the group, got %q", block)
		}
	}
}

func TestABotOutsideTheGroupCannotTakeItsTask(t *testing.T) {
	test := newFixture(t)
	outsider := test.addOtherBot(t, "scout", "Scout")
	group := test.addGroup(t, test.bot.ID)
	task, _ := test.service.AddGroupTask(context.Background(), group.ID, "Pricing research", "")

	_, err := test.service.Take(context.Background(), task.ID, outsider.ID, "", "irfan")

	if err != errNotInGroup {
		t.Fatalf("expected errNotInGroup, got %v", err)
	}
}

func TestATakenGroupTaskShowsOnTheTakersListOnlyWhileItWorks(t *testing.T) {
	test := newFixture(t)
	group := test.addGroup(t, test.bot.ID)
	ctx := context.Background()
	task, _ := test.service.AddGroupTask(ctx, group.ID, "Pricing research", "")
	release := make(chan struct{})
	test.harness.mutex.Lock()
	test.harness.release = release
	test.harness.mutex.Unlock()
	started, err := test.service.Take(ctx, task.ID, test.bot.ID, "", "irfan")
	if err != nil {
		t.Fatalf("take: %v", err)
	}

	whileWorking, _ := test.service.Tasks(ctx, test.bot.ID)
	close(release)
	test.waitFinished(t, started.SessionID)
	stored, _ := test.store.BotTask(ctx, task.ID)
	test.service.setStatus(ctx, &stored, store.TaskReview)
	afterwards, _ := test.service.Tasks(ctx, test.bot.ID)
	onGroup, _ := test.service.GroupTasks(ctx, group.ID)

	if len(whileWorking) != 1 || whileWorking[0].GroupName != "Launch" {
		t.Fatalf("expected the working group task on the bot's list, got %+v", whileWorking)
	}
	if len(afterwards) != 0 {
		t.Fatalf("expected a ready group task to leave the bot's list, got %+v", afterwards)
	}
	if len(onGroup) != 1 || onGroup[0].State != api.TaskReview || onGroup[0].BotID != test.bot.ID {
		t.Fatalf("expected the task ready on the group's list, got %+v", onGroup)
	}
}
