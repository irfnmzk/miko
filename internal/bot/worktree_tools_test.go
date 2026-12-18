package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/worktree"
)

func TestTheMainChatOpensItsWorktreeUnderMain(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)

	result, err := callAs(t, test, toolOwner{botID: created.ID}, "open_worktree", map[string]any{"repo": "irfnmzk/miko", "slug": "typo in readme"})

	if err != nil || !strings.Contains(result.Text, "worktrees/main/miko on branch miko/typo-in-readme, from origin/main") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
	if open := test.bots.options.Worktrees.Of(context.Background(), created.ID, worktree.MainChat); len(open) != 1 {
		t.Fatalf("expected one main chat worktree, got %v", open)
	}
}

func TestAThreadsWorktreeBelongsToItsTask(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	result, err := callAs(t, test, toolOwner{botID: created.ID, threadID: started.ID}, "open_worktree", map[string]any{"repo": "irfnmzk/miko", "slug": "review-42"})

	if err != nil || !strings.Contains(result.Text, "worktrees/"+started.TaskID+"/miko") {
		t.Fatalf("got %q, %v", result.Text, err)
	}
	task, _ := test.bots.options.Threads.Task(context.Background(), started.TaskID)
	if task.Thread == nil || len(task.Thread.Worktrees) != 1 || task.Thread.Worktrees[0].Branch != "miko/review-42" {
		t.Fatalf("expected the branch on the task, got %+v", task.Thread)
	}
}

func TestClosingAWorktreeSaysWhatHappenedToItsBranch(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	owner := toolOwner{botID: created.ID}
	callAs(t, test, owner, "open_worktree", map[string]any{"repo": "irfnmzk/miko", "slug": "typo"})

	result, err := callAs(t, test, owner, "close_worktree", map[string]any{"repo": "miko"})

	if err != nil || result.Text != "Removed the worktree of miko and deleted its branch miko/typo." {
		t.Fatalf("got %q, %v", result.Text, err)
	}
}

func TestEveryChatHasTheWorktreeTools(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	for _, owner := range []toolOwner{{botID: created.ID}, {botID: created.ID, threadID: started.ID}} {
		names := toolNames(toolsOf(t, test, owner))
		if !names["open_worktree"] || !names["close_worktree"] {
			t.Fatalf("expected the worktree tools for %+v", owner)
		}
	}
}

func TestTheBotSetsItsTasksBranchWithUpdateTask(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	_, err := callAs(t, test, toolOwner{botID: created.ID, threadID: started.ID}, "update_task", map[string]any{"branch": "release/2.1"})
	_, badErr := callAs(t, test, toolOwner{botID: created.ID}, "update_task", map[string]any{"id": started.TaskID, "branch": "two words"})

	task, _ := test.bots.options.Threads.Task(context.Background(), started.TaskID)
	if err != nil || task.Branch != "release/2.1" {
		t.Fatalf("expected the branch set, got %q, %v", task.Branch, err)
	}
	if badErr == nil {
		t.Fatal("expected a branch with spaces refused")
	}
}

func TestOpeningAWorktreeLeavesTheTasksBranchToTheBot(t *testing.T) {
	test := newThreadFixture(t)
	created := createBot(t, test)
	started := startedThread(t, test, created.ID)

	callAs(t, test, toolOwner{botID: created.ID, threadID: started.ID}, "open_worktree", map[string]any{"repo": "irfnmzk/miko", "slug": "typo"})

	if task, _ := test.store.BotTask(context.Background(), started.TaskID); task.Branch != "" {
		t.Fatalf("expected the task untouched, got %q", task.Branch)
	}
}
