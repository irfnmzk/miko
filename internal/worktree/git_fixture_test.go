package worktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type gitFixture struct {
	home   string
	origin string
	seed   string
}

func newGitFixture(t *testing.T, defaultBranch string) gitFixture {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := t.TempDir()
	fixture := gitFixture{home: filepath.Join(root, "home"), origin: filepath.Join(root, "origin.git"), seed: filepath.Join(root, "seed")}
	os.MkdirAll(fixture.home, 0o755)
	fixture.git(t, root, "init", "--bare", "--initial-branch="+defaultBranch, fixture.origin)
	fixture.git(t, root, "clone", fixture.origin, fixture.seed)
	fixture.git(t, fixture.seed, "commit", "--allow-empty", "-m", "start")
	fixture.git(t, fixture.seed, "push", "origin", "HEAD:"+defaultBranch)
	return fixture
}

func (fixture gitFixture) environment() []string {
	return append(os.Environ(),
		"HOME="+fixture.home,
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=miko", "GIT_AUTHOR_EMAIL=miko@example.com",
		"GIT_COMMITTER_NAME=miko", "GIT_COMMITTER_EMAIL=miko@example.com",
	)
}

func (fixture gitFixture) git(t *testing.T, directory string, arguments ...string) string {
	t.Helper()
	output, err := fixture.run(directory, "git", arguments...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return strings.TrimSpace(output)
}

func (fixture gitFixture) run(directory string, name string, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, name, arguments...)
	command.Dir = directory
	command.Env = fixture.environment()
	output, err := command.CombinedOutput()
	return string(output), err
}

func (fixture gitFixture) pushFromSeed(t *testing.T, branch string, message string) {
	t.Helper()
	fixture.git(t, fixture.seed, "commit", "--allow-empty", "-m", message)
	fixture.git(t, fixture.seed, "push", "origin", "HEAD:"+branch)
}

func (fixture gitFixture) branches(t *testing.T) string {
	t.Helper()
	return fixture.git(t, filepath.Join(fixture.home, "repos", "app.git"), "branch", "--list", "miko/*")
}
