package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newRepository(t *testing.T, withCommit bool) string {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	directory := t.TempDir()
	ctx := context.Background()
	if _, err := run(ctx, directory, "init", "--initial-branch", "main"); err != nil {
		t.Fatalf("init: %v", err)
	}
	if withCommit {
		os.WriteFile(filepath.Join(directory, "readme.md"), []byte("hello"), 0o644)
		if err := CommitEverything(ctx, directory, "first"); err != nil {
			t.Fatalf("commit: %v", err)
		}
	}
	return directory
}

func TestAPlainFolderIsNotARepository(t *testing.T) {
	if IsRepository(context.Background(), t.TempDir()) {
		t.Fatal("expected a plain folder not to be a repository")
	}
}

func TestARepositoryReportsItsCurrentBranch(t *testing.T) {
	repository := newRepository(t, true)

	branch, err := CurrentBranch(context.Background(), repository)

	if err != nil || branch != "main" {
		t.Fatalf("expected main, got %q and %v", branch, err)
	}
}

func TestBranchNamesAreValidated(t *testing.T) {
	repository := newRepository(t, true)
	ctx := context.Background()

	for _, name := range []string{"", "has space", "ends.lock", "a..b", " padded"} {
		if !errors.Is(ValidateBranchName(ctx, repository, name), ErrInvalidBranchName) {
			t.Errorf("expected %q to be rejected", name)
		}
	}
	if err := ValidateBranchName(ctx, repository, "42-fix-login"); err != nil {
		t.Fatalf("expected a normal name to pass: %v", err)
	}
}

func TestAddingAWorktreeCreatesTheBranchAndRecordsItsBase(t *testing.T) {
	repository := newRepository(t, true)
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "worktrees", "repo", "42-fix-login")

	if err := AddWorktree(ctx, repository, path, "42-fix-login", "main"); err != nil {
		t.Fatalf("add worktree: %v", err)
	}

	branch, _ := CurrentBranch(ctx, path)
	base, _ := run(ctx, repository, "config", "branch.42-fix-login.miko-base")
	if branch != "42-fix-login" || base != "main" {
		t.Fatalf("expected branch 42-fix-login based on main, got %q based on %q", branch, base)
	}
}

func TestAnExistingBranchIsRefused(t *testing.T) {
	repository := newRepository(t, true)
	ctx := context.Background()

	err := AddWorktree(ctx, repository, filepath.Join(t.TempDir(), "worktree"), "main", "main")

	if !errors.Is(err, ErrBranchExists) {
		t.Fatalf("expected ErrBranchExists, got %v", err)
	}
}

func TestARepositoryWithoutCommitsCannotMakeWorktrees(t *testing.T) {
	repository := newRepository(t, false)

	err := AddWorktree(context.Background(), repository, filepath.Join(t.TempDir(), "worktree"), "feature", "main")

	if !errors.Is(err, ErrNoCommits) {
		t.Fatalf("expected ErrNoCommits, got %v", err)
	}
}

func TestInitializingAndCommittingMakesAUsableRepository(t *testing.T) {
	newRepository(t, false)
	directory := t.TempDir()
	ctx := context.Background()

	if err := Initialize(ctx, directory); err != nil {
		t.Fatalf("initialize: %v", err)
	}
	if err := CommitEverything(ctx, directory, "Initial commit"); err != nil {
		t.Fatalf("commit: %v", err)
	}

	if !IsRepository(ctx, directory) || !HasCommits(ctx, directory) {
		t.Fatal("expected a repository with a commit")
	}
}
