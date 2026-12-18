//go:build !windows

package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (fixture gitFixture) open(target string, branch string) (string, error) {
	return fixture.run(fixture.home, "bash", "-c", openLine(fixture.origin, "repos/app.git", target, branch))
}

func (fixture gitFixture) close(target string, branch string) (string, error) {
	return fixture.run(fixture.home, "bash", "-c", closeLine("repos/app.git", target, branch))
}

func TestOpeningClonesABareStoreAndBranchesFromTheDefaultBranch(t *testing.T) {
	fixture := newGitFixture(t, "trunk")

	output, err := fixture.open("worktrees/t1/app", "miko/fix-login")

	if err != nil || lastLine(output) != "origin/trunk" {
		t.Fatalf("open: %v\n%s", err, output)
	}
	store := filepath.Join(fixture.home, "repos", "app.git")
	if fixture.git(t, store, "rev-parse", "--is-bare-repository") != "true" {
		t.Fatal("expected a bare store")
	}
	worktree := filepath.Join(fixture.home, "worktrees", "t1", "app")
	if branch := fixture.git(t, worktree, "branch", "--show-current"); branch != "miko/fix-login" {
		t.Fatalf("expected the worktree on miko/fix-login, got %q", branch)
	}
	if upstream, err := fixture.run(worktree, "git", "rev-parse", "--abbrev-ref", "@{upstream}"); err == nil {
		t.Fatalf("expected no upstream, so a push never lands on the default branch, got %q", upstream)
	}
}

func TestOpeningAgainFetchesNewWorkIntoTheSameStore(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/first")
	fixture.pushFromSeed(t, "main", "newer work")

	output, err := fixture.open("worktrees/t2/app", "miko/second")

	if err != nil {
		t.Fatalf("open: %v\n%s", err, output)
	}
	log := fixture.git(t, filepath.Join(fixture.home, "worktrees", "t2", "app"), "log", "--format=%s", "-1")
	if log != "newer work" {
		t.Fatalf("expected the second worktree to start from the newest commit, got %q", log)
	}
}

func TestOpeningRefusesAStoreThatHoldsAnotherRepository(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/first")
	other := newGitFixture(t, "main")
	fixture.origin = other.origin

	output, err := fixture.open("worktrees/t2/app", "miko/second")

	if err == nil || !strings.Contains(output, "already holds") {
		t.Fatalf("expected the other repository refused, got %v\n%s", err, output)
	}
}

func TestClosingDeletesABranchWithNothingNew(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/empty")

	output, err := fixture.close("worktrees/t1/app", "miko/empty")

	if err != nil || lastLine(output) != "deleted" {
		t.Fatalf("close: %v\n%s", err, output)
	}
	if _, err := os.Stat(filepath.Join(fixture.home, "worktrees", "t1")); !os.IsNotExist(err) {
		t.Fatalf("expected the worktree and its empty owner folder removed, got %v", err)
	}
	if strings.Contains(fixture.branches(t), "miko/empty") {
		t.Fatal("expected the branch deleted")
	}
}

func TestClosingKeepsABranchWithUnpushedCommits(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/work")
	fixture.git(t, filepath.Join(fixture.home, "worktrees", "t1", "app"), "commit", "--allow-empty", "-m", "unpushed")

	output, err := fixture.close("worktrees/t1/app", "miko/work")

	if err != nil || lastLine(output) != "kept" || !strings.Contains(fixture.branches(t), "miko/work") {
		t.Fatalf("expected the branch kept, got %v\n%s", err, output)
	}
}

func TestClosingDeletesABranchThatIsFullyPushed(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/pushed")
	worktree := filepath.Join(fixture.home, "worktrees", "t1", "app")
	fixture.git(t, worktree, "commit", "--allow-empty", "-m", "pushed work")
	fixture.git(t, worktree, "push", "origin", "miko/pushed")

	output, err := fixture.close("worktrees/t1/app", "miko/pushed")

	if err != nil || lastLine(output) != "deleted" {
		t.Fatalf("expected the pushed branch deleted, got %v\n%s", err, output)
	}
}

func TestClosingRefusesAWorktreeWithUncommittedChanges(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open("worktrees/t1/app", "miko/dirty")
	worktree := filepath.Join(fixture.home, "worktrees", "t1", "app")
	os.WriteFile(filepath.Join(worktree, "draft.txt"), []byte("draft"), 0o644)

	output, err := fixture.close("worktrees/t1/app", "miko/dirty")

	if err == nil || !strings.Contains(output, "uncommitted changes") {
		t.Fatalf("expected the dirty worktree refused, got %v\n%s", err, output)
	}
	if _, err := os.Stat(filepath.Join(worktree, "draft.txt")); err != nil {
		t.Fatalf("expected the draft kept, got %v", err)
	}
}
