package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

type ignoredEvents struct{}

func (ignoredEvents) Publish(api.Event) {}

func newTestService(t *testing.T) (*Service, string) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_NAME", "test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	home := t.TempDir()
	return NewService(Options{Store: database, Publisher: ignoredEvents{}, Home: home}), home
}

func expectProblem(t *testing.T, err error, fragment string) {
	t.Helper()
	message, isProblem := problem.Message(err)
	if !isProblem || !strings.Contains(message, fragment) {
		t.Fatalf("expected a problem mentioning %q, got %v", fragment, err)
	}
}

func TestAddingAFolderUsesItsNameAndTildePath(t *testing.T) {
	service, home := newTestService(t)
	os.MkdirAll(filepath.Join(home, "code", "app"), 0o755)

	added, err := service.Add(context.Background(), "~/code/app")

	if err != nil || added.Name != "app" || added.Path != filepath.Join(home, "code", "app") || added.IsRepository {
		t.Fatalf("unexpected project %+v and %v", added, err)
	}
}

func TestAddingTheSameFolderTwiceIsRefused(t *testing.T) {
	service, home := newTestService(t)
	ctx := context.Background()
	service.Add(ctx, home)

	_, err := service.Add(ctx, home)

	expectProblem(t, err, "already a project")
}

func TestAddingSomethingThatIsNotAFolderIsRefused(t *testing.T) {
	service, home := newTestService(t)
	ctx := context.Background()

	_, err := service.Add(ctx, filepath.Join(home, "missing"))
	expectProblem(t, err, "is not a folder")

	_, err = service.Add(ctx, "relative/path")
	expectProblem(t, err, "full path")
}

func TestAFolderInsideARepositoryPointsToItsRoot(t *testing.T) {
	service, home := newTestService(t)
	exec.Command("git", "init", home).Run()
	inner := filepath.Join(home, "src")
	os.MkdirAll(inner, 0o755)

	_, err := service.Add(context.Background(), inner)

	expectProblem(t, err, "inside the repository")
}

func TestInitializingGitGivesTheProjectAFirstCommit(t *testing.T) {
	service, home := newTestService(t)
	ctx := context.Background()
	os.WriteFile(filepath.Join(home, "notes.md"), []byte("hello"), 0o644)
	added, _ := service.Add(ctx, home)

	initialized, err := service.InitializeGit(ctx, added.ID)

	if err != nil || !initialized.IsRepository || !initialized.HasCommits || initialized.CurrentBranch == "" {
		t.Fatalf("expected a repository with a commit, got %+v and %v", initialized, err)
	}
}

func TestFolderSuggestionsListVisibleSubfoldersInOrder(t *testing.T) {
	service, home := newTestService(t)
	for _, name := range []string{"zeta", "Alpha", ".hidden"} {
		os.MkdirAll(filepath.Join(home, name), 0o755)
	}
	os.WriteFile(filepath.Join(home, "file.txt"), nil, 0o644)

	listing, err := service.Folders(context.Background(), "")

	if err != nil || len(listing.Folders) != 2 || listing.Folders[0].Name != "Alpha" || listing.Folders[1].Name != "zeta" {
		t.Fatalf("unexpected listing %+v and %v", listing, err)
	}
}
