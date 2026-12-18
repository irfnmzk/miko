package thread

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func runIn(t *testing.T, home string, directory string, arguments ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	command.Dir = directory
	command.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=miko", "GIT_AUTHOR_EMAIL=miko@example.com", "GIT_COMMITTER_NAME=miko", "GIT_COMMITTER_EMAIL=miko@example.com")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", arguments, err, output)
	}
	return string(output)
}

func needsBash(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("this is the bash script; Windows runs the PowerShell one")
	}
}

func TestCleanUpRemovesWorktreesAndOnlyBranchesWithNothingNew(t *testing.T) {
	needsBash(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	home := t.TempDir()
	origin := filepath.Join(home, "origin.git")
	runIn(t, home, home, "git", "init", "--bare", "--initial-branch=main", origin)
	seed := filepath.Join(home, "seed")
	runIn(t, home, home, "git", "clone", origin, seed)
	runIn(t, home, seed, "git", "commit", "--allow-empty", "-m", "start")
	runIn(t, home, seed, "git", "push", "origin", "HEAD:main")
	repository := filepath.Join(home, "repos", "app")
	runIn(t, home, home, "git", "clone", origin, repository)
	folder := filepath.Join(home, "threads", "t1")
	runIn(t, home, repository, "git", "worktree", "add", filepath.Join(folder, "empty"), "-b", "miko/empty", "origin/main")
	runIn(t, home, repository, "git", "worktree", "add", filepath.Join(folder, "work"), "-b", "miko/work", "origin/main")
	runIn(t, home, filepath.Join(folder, "work"), "git", "commit", "--allow-empty", "-m", "unpushed work")

	runIn(t, home, home, "bash", "-c", cleanUpLine(folder, nil))

	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatalf("expected the thread folder removed, got %v", err)
	}
	branches := runIn(t, home, repository, "git", "branch", "--list", "miko/*")
	if strings.Contains(branches, "miko/empty") || !strings.Contains(branches, "miko/work") {
		t.Fatalf("expected only the branch with new work kept, got %q", branches)
	}
	if worktrees := runIn(t, home, repository, "git", "worktree", "list"); strings.Count(worktrees, "\n") != 1 {
		t.Fatalf("expected only the main worktree left, got %q", worktrees)
	}
}

func TestCleanUpKeepsThePagesTheTaskShowed(t *testing.T) {
	needsBash(t)
	home := t.TempDir()
	folder := filepath.Join(home, "threads", "t1")
	os.MkdirAll(filepath.Join(folder, "charts"), 0o755)
	os.WriteFile(filepath.Join(folder, "report.html"), []byte("<p>report</p>"), 0o644)
	os.WriteFile(filepath.Join(folder, "charts", "sales.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(folder, "scratch.json"), []byte("{}"), 0o644)

	runIn(t, home, home, "bash", "-c", cleanUpLine(folder, []string{"report.html", "charts/sales.svg", "gone.html"}))

	if text, err := os.ReadFile(filepath.Join(folder, "report.html")); err != nil || string(text) != "<p>report</p>" {
		t.Fatalf("expected the report kept, got %q, %v", text, err)
	}
	if _, err := os.Stat(filepath.Join(folder, "charts", "sales.svg")); err != nil {
		t.Fatalf("expected the chart kept: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folder, "scratch.json")); !os.IsNotExist(err) {
		t.Fatalf("expected the scratch file removed, got %v", err)
	}
}
