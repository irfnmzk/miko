package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestAScratchSessionHasNoDiff(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	diff, err := test.service.Diff(ctx, created.ID, api.DiffUncommitted)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}

	if diff.IsRepository {
		t.Fatal("expected a scratch session not to be a repository")
	}
}

func TestAWorktreeSessionDiffsAgainstItsBaseBranch(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	project := addProject(t, test, true)
	created, err := test.service.CreateSession(ctx, api.CreateSessionRequest{ProjectID: project.ID, Location: LocationWorktree, Branch: "feature"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	os.WriteFile(filepath.Join(created.Cwd, "feature.txt"), []byte("new"), 0o644)
	runGit(t, created.Cwd, "add", "--all")
	runGit(t, created.Cwd, "commit", "--message", "feature")
	os.WriteFile(filepath.Join(created.Cwd, "readme.md"), []byte("changed"), 0o644)

	branch, err := test.service.Diff(ctx, created.ID, api.DiffBranch)
	if err != nil {
		t.Fatalf("branch diff: %v", err)
	}
	uncommitted, _ := test.service.Diff(ctx, created.ID, api.DiffUncommitted)

	if branch.BaseRef != "main" || !strings.Contains(branch.Patch, "b/feature.txt") || !strings.Contains(branch.Patch, "b/readme.md") {
		t.Fatalf("unexpected branch diff %+v", branch)
	}
	if strings.Contains(uncommitted.Patch, "feature.txt") || !strings.Contains(uncommitted.Patch, "+changed") {
		t.Fatalf("unexpected uncommitted diff %+v", uncommitted)
	}
}

func TestAnUnknownDiffScopeIsRefused(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	created, _ := test.service.CreateSession(context.Background(), api.CreateSessionRequest{Location: LocationScratch})

	_, err := test.service.Diff(context.Background(), created.ID, "everything")

	expectProblem(t, err, "Unknown diff scope")
}
