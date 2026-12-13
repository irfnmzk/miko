package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUncommittedChangesIncludeNewFiles(t *testing.T) {
	repository := newRepository(t, true)
	os.WriteFile(filepath.Join(repository, "readme.md"), []byte("hello there"), 0o644)
	os.WriteFile(filepath.Join(repository, "notes.txt"), []byte("new"), 0o644)

	patch, err := UncommittedChanges(context.Background(), repository)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}

	if !strings.Contains(patch.Text, "+hello there") || !strings.Contains(patch.Text, "+++ b/notes.txt") {
		t.Fatalf("expected the edit and the new file, got %q", patch.Text)
	}
	if patch.BaseRef != "HEAD" || patch.Truncated {
		t.Fatalf("unexpected patch metadata %+v", patch)
	}
}

func TestUncommittedChangesWorkBeforeTheFirstCommit(t *testing.T) {
	repository := newRepository(t, false)
	os.WriteFile(filepath.Join(repository, "first.txt"), []byte("one"), 0o644)

	patch, err := UncommittedChanges(context.Background(), repository)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}

	if !strings.Contains(patch.Text, "+++ b/first.txt") {
		t.Fatalf("expected the new file, got %q", patch.Text)
	}
}

func TestBranchChangesCoverCommitsAndWorkInProgress(t *testing.T) {
	repository := newRepository(t, true)
	ctx := context.Background()
	run(ctx, repository, "switch", "-c", "feature")
	os.WriteFile(filepath.Join(repository, "committed.txt"), []byte("done"), 0o644)
	CommitEverything(ctx, repository, "feature work")
	os.WriteFile(filepath.Join(repository, "pending.txt"), []byte("wip"), 0o644)

	patch, err := BranchChanges(ctx, repository, "main")
	if err != nil {
		t.Fatalf("diff: %v", err)
	}

	if !strings.Contains(patch.Text, "b/committed.txt") || !strings.Contains(patch.Text, "b/pending.txt") || strings.Contains(patch.Text, "readme.md") {
		t.Fatalf("expected only the branch's changes, got %q", patch.Text)
	}
	if patch.BaseRef != "main" {
		t.Fatalf("expected main as the base, got %q", patch.BaseRef)
	}
}

func TestTheDefaultBranchFallsBackToMain(t *testing.T) {
	repository := newRepository(t, true)

	if branch := DefaultBranch(context.Background(), repository); branch != "main" {
		t.Fatalf("expected main, got %q", branch)
	}
}

func TestALargePatchIsCutBetweenFiles(t *testing.T) {
	patch := "diff --git a/one b/one\n+1\ndiff --git a/two b/two\n+2\n"

	cut := cutAtFileBoundary(patch, len(patch)-2)

	if cut != "diff --git a/one b/one\n+1\n" {
		t.Fatalf("unexpected cut %q", cut)
	}
}
