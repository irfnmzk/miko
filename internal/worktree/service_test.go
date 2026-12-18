package worktree

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/store"
)

type recordingRunner struct {
	lines  []string
	output string
}

func (runner *recordingRunner) run(_ context.Context, _ string, line string, _ string) (string, error) {
	runner.lines = append(runner.lines, line)
	return runner.output, nil
}

func newService(t *testing.T, home string) (*Service, *recordingRunner) {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	runner := &recordingRunner{output: "origin/trunk"}
	return NewService(Options{Store: database, Run: runner.run, Home: func(string) string { return home }}), runner
}

func TestOpeningRecordsTheWorktreeWithItsFullPath(t *testing.T) {
	service, runner := newService(t, "/home/miko/bots/dev/home")

	opened, created, err := service.Open(context.Background(), "dev", "a1b2c3d4", "irfnmzk/miko", "Fix login")

	if err != nil || !created {
		t.Fatalf("open: %v, created %v", err, created)
	}
	want := store.Worktree{BotID: "dev", Owner: "a1b2c3d4", Repo: "miko", Source: "https://github.com/irfnmzk/miko.git", Branch: "miko/fix-login", Base: "origin/trunk", Path: "/home/miko/bots/dev/home/worktrees/a1b2c3d4/miko"}
	opened.CreatedAt = want.CreatedAt
	if opened != want {
		t.Fatalf("got %+v", opened)
	}
	if len(runner.lines) != 1 || !strings.Contains(runner.lines[0], "'repos/miko.git' 'worktrees/a1b2c3d4/miko' 'miko/fix-login'") {
		t.Fatalf("unexpected command %v", runner.lines)
	}
}

func TestOpeningTheSameRepositoryAgainInAChatGivesTheSameWorktree(t *testing.T) {
	service, runner := newService(t, "/home/miko/bots/dev/home")
	ctx := context.Background()
	first, _, _ := service.Open(ctx, "dev", "main", "irfnmzk/miko", "first")

	second, created, err := service.Open(ctx, "dev", "main", "irfnmzk/miko", "second")

	if err != nil || created || second.Branch != first.Branch || len(runner.lines) != 1 {
		t.Fatalf("expected the first worktree back, got %+v, created %v, %v", second, created, err)
	}
}

func TestEachChatGetsItsOwnWorktreeOfARepository(t *testing.T) {
	service, _ := newService(t, "/home/miko/bots/dev/home")
	ctx := context.Background()
	service.Open(ctx, "dev", "main", "irfnmzk/miko", "edit")
	service.Open(ctx, "dev", "a1b2c3d4", "irfnmzk/miko", "feature")

	main, task := service.Of(ctx, "dev", "main"), service.Of(ctx, "dev", "a1b2c3d4")

	if len(main) != 1 || len(task) != 1 || main[0].Path == task[0].Path {
		t.Fatalf("expected separate worktrees, got %v and %v", main, task)
	}
}

func TestClosingForgetsTheWorktreeAndSaysWhetherTheBranchWent(t *testing.T) {
	service, runner := newService(t, "/home/miko/bots/dev/home")
	ctx := context.Background()
	service.Open(ctx, "dev", "main", "irfnmzk/miko", "edit")
	runner.output = "kept"

	closed, err := service.Close(ctx, "dev", "main", "miko")

	if err != nil || closed.BranchDeleted || closed.Worktree.Branch != "miko/edit" || len(service.Of(ctx, "dev", "main")) != 0 {
		t.Fatalf("got %+v, %v", closed, err)
	}
	if _, err := service.Close(ctx, "dev", "main", "miko"); err == nil {
		t.Fatal("expected closing it twice to be refused")
	}
}

func TestPathsOnAWindowsPCUseBackslashes(t *testing.T) {
	if got := inHome(`C:\Users\ana\miko\dev`, "worktrees/main/miko"); got != `C:\Users\ana\miko\dev\worktrees\main\miko` {
		t.Fatalf("got %q", got)
	}
}

func TestAFailedSignInTellsTheBotToSignInFirst(t *testing.T) {
	service, _ := newService(t, "/home/miko/bots/dev/home")
	service.options.Run = func(context.Context, string, string, string) (string, error) {
		return "fatal: could not read Username for 'https://github.com': terminal prompts disabled", errors.New("exit 128")
	}

	_, _, err := service.Open(context.Background(), "dev", "main", "irfnmzk/private", "fix")

	if err == nil || !strings.Contains(err.Error(), "Sign in to GitHub first") {
		t.Fatalf("expected the sign-in hint, got %v", err)
	}
}
