//go:build windows

package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (fixture gitFixture) open(target string, branch string) (string, error) {
	return fixture.powerShell(openWindowsLine(fixture.origin, `repos\app.git`, target, branch))
}

func (fixture gitFixture) close(target string, branch string) (string, error) {
	return fixture.powerShell(closeWindowsLine(`repos\app.git`, target, branch))
}

func (fixture gitFixture) powerShell(script string) (string, error) {
	return fixture.run(fixture.home, "powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
}

func TestWindowsOpeningClonesABareStoreAndBranchesFromTheDefaultBranch(t *testing.T) {
	fixture := newGitFixture(t, "trunk")

	output, err := fixture.open(`worktrees\t1\app`, "miko/fix-login")

	if err != nil || lastLine(output) != "origin/trunk" {
		t.Fatalf("open: %v\n%s", err, output)
	}
	worktree := filepath.Join(fixture.home, "worktrees", "t1", "app")
	if branch := fixture.git(t, worktree, "branch", "--show-current"); branch != "miko/fix-login" {
		t.Fatalf("expected the worktree on miko/fix-login, got %q", branch)
	}
	if fixture.git(t, filepath.Join(fixture.home, "repos", "app.git"), "rev-parse", "--is-bare-repository") != "true" {
		t.Fatal("expected a bare store")
	}
}

func TestWindowsOpeningRefusesAStoreThatHoldsAnotherRepository(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open(`worktrees\t1\app`, "miko/first")
	fixture.origin = newGitFixture(t, "main").origin

	output, err := fixture.open(`worktrees\t2\app`, "miko/second")

	if err == nil || !strings.Contains(output, "already holds") {
		t.Fatalf("expected the other repository refused, got %v\n%s", err, output)
	}
}

func TestWindowsClosingDeletesOnlyBranchesWithNothingUnpushed(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open(`worktrees\t1\app`, "miko/empty")
	fixture.open(`worktrees\t2\app`, "miko/work")
	fixture.git(t, filepath.Join(fixture.home, "worktrees", "t2", "app"), "commit", "--allow-empty", "-m", "unpushed")

	empty, emptyErr := fixture.close(`worktrees\t1\app`, "miko/empty")
	work, workErr := fixture.close(`worktrees\t2\app`, "miko/work")

	if emptyErr != nil || lastLine(empty) != "deleted" || workErr != nil || lastLine(work) != "kept" {
		t.Fatalf("got %v %q and %v %q", emptyErr, empty, workErr, work)
	}
	if _, err := os.Stat(filepath.Join(fixture.home, "worktrees", "t2")); !os.IsNotExist(err) {
		t.Fatalf("expected the worktree and its empty owner folder removed, got %v", err)
	}
}

func TestWindowsClosingRefusesAWorktreeWithUncommittedChanges(t *testing.T) {
	fixture := newGitFixture(t, "main")
	fixture.open(`worktrees\t1\app`, "miko/dirty")
	os.WriteFile(filepath.Join(fixture.home, "worktrees", "t1", "app", "draft.txt"), []byte("draft"), 0o644)

	output, err := fixture.close(`worktrees\t1\app`, "miko/dirty")

	if err == nil || !strings.Contains(output, "uncommitted changes") {
		t.Fatalf("expected the dirty worktree refused, got %v\n%s", err, output)
	}
}
