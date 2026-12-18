package store

import (
	"context"
	"testing"
	"time"
)

func TestOnlyOneBotCanTakeAGroupTask(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()
	moment := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	store.CreateSession(ctx, Session{ID: "chat", Location: "group", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
	for _, id := range []string{"lead", "scout"} {
		store.CreateSession(ctx, Session{ID: id + "-chat", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment})
		if err := store.CreateBot(ctx, Bot{ID: id, Name: id, SessionID: id + "-chat", CreatedAt: moment, UpdatedAt: moment}); err != nil {
			t.Fatalf("create bot: %v", err)
		}
	}
	if err := store.CreateGroup(ctx, Group{ID: "g1", Name: "Launch", SessionID: "chat", BotIDs: []string{"lead", "scout"}, CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create group: %v", err)
	}
	if err := store.CreateBotTask(ctx, BotTask{ID: "t1", GroupID: "g1", Title: "Pricing", Status: TaskTodo, CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create task: %v", err)
	}

	first := store.TakeGroupTask(ctx, "t1", "scout", moment)
	second := store.TakeGroupTask(ctx, "t1", "lead", moment)

	task, _ := store.BotTask(ctx, "t1")
	if first != nil || second == nil || task.BotID != "scout" || task.GroupID != "g1" {
		t.Fatalf("expected only scout to take it, got %v, %v, %+v", first, second, task)
	}
	open, _ := store.OpenGroupTasks(ctx, "g1")
	mine, _ := store.BotTasks(ctx, "scout", 10)
	if len(open) != 1 || len(mine) != 1 {
		t.Fatalf("expected the task on the group's list and scout's, got %d and %d", len(open), len(mine))
	}
}

func TestATaskNeedsABotOrAGroup(t *testing.T) {
	store := openTestStore(t)
	moment := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

	err := store.CreateBotTask(context.Background(), BotTask{ID: "t1", Title: "Orphan", Status: TaskTodo, CreatedAt: moment, UpdatedAt: moment})

	if err == nil {
		t.Fatal("expected a task with neither a bot nor a group refused")
	}
}
