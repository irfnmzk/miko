package session

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func useTestGitIdentity(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
}

func runGit(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}

func addProject(t *testing.T, test fixture, withRepository bool) store.Project {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app")
	os.MkdirAll(path, 0o755)
	if withRepository {
		useTestGitIdentity(t)
		runGit(t, path, "init", "--initial-branch", "main")
		os.WriteFile(filepath.Join(path, "readme.md"), []byte("hello"), 0o644)
		runGit(t, path, "add", "--all")
		runGit(t, path, "commit", "--message", "first")
	}
	project := store.Project{ID: "project", Name: "app", Path: path, CreatedAt: time.Now()}
	if err := test.store.CreateProject(context.Background(), project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func expectProblem(t *testing.T, err error, fragment string) {
	t.Helper()
	message, isProblem := problem.Message(err)
	if !isProblem || !strings.Contains(message, fragment) {
		t.Fatalf("expected a problem mentioning %q, got %v", fragment, err)
	}
}

func TestAFolderSessionRunsInTheProjectFolder(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	project := addProject(t, test, false)

	created, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{ProjectID: project.ID, Location: LocationFolder})

	if err != nil || created.Cwd != project.Path || created.ProjectID != project.ID {
		t.Fatalf("expected a session in %s, got %+v and %v", project.Path, created, err)
	}
}

func TestAWorktreeSessionGetsItsOwnBranchAndFolder(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	project := addProject(t, test, true)

	created, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{
		ProjectID: project.ID, Location: LocationWorktree, Branch: "42-fix-login",
	})

	if err != nil {
		t.Fatalf("create worktree session: %v", err)
	}
	if created.Branch != "42-fix-login" || created.BaseBranch != "main" || !strings.HasSuffix(created.Cwd, filepath.Join("app", "42-fix-login")) {
		t.Fatalf("unexpected session %+v", created)
	}
	if _, err := os.Stat(filepath.Join(created.Cwd, "readme.md")); err != nil {
		t.Fatalf("expected the worktree to contain the repository files: %v", err)
	}
}

func TestBranchNamesWithSlashesBecomeOneFolder(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	project := addProject(t, test, true)

	created, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{
		ProjectID: project.ID, Location: LocationWorktree, Branch: "feature/login",
	})

	if err != nil || filepath.Base(created.Cwd) != "feature-login" {
		t.Fatalf("expected folder feature-login, got %+v and %v", created, err)
	}
}

func TestWorktreeMistakesAreExplained(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	project := addProject(t, test, true)
	ctx := context.Background()

	_, err := test.service.CreateSession(ctx, api.CreateSessionRequest{ProjectID: project.ID, Location: LocationWorktree, Branch: "bad name"})
	expectProblem(t, err, "not a valid branch name")

	_, err = test.service.CreateSession(ctx, api.CreateSessionRequest{ProjectID: project.ID, Location: LocationWorktree, Branch: "main"})
	expectProblem(t, err, "already exists")

	_, err = test.service.CreateSession(ctx, api.CreateSessionRequest{ProjectID: project.ID, Location: LocationWorktree, Branch: "new", BaseBranch: "missing"})
	expectProblem(t, err, "does not exist")
}

func TestAWorktreeNeedsAGitRepository(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	project := addProject(t, test, false)

	_, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{ProjectID: project.ID, Location: LocationWorktree, Branch: "feature"})

	expectProblem(t, err, "need a git repository")
}

func TestAProjectSessionNeedsAProject(t *testing.T) {
	test := newFixture(t, &fakeHarness{})

	_, err := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationFolder})

	expectProblem(t, err, "Choose a project")
}
