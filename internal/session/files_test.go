package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestFilesAreReadAndSavedInTheSessionFolder(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	os.WriteFile(filepath.Join(created.Cwd, "notes.md"), []byte("draft"), 0o644)

	listing, err := test.service.ListFiles(ctx, created.ID, "")
	if err != nil || len(listing.Entries) != 1 || listing.Entries[0].Path != "notes.md" {
		t.Fatalf("unexpected listing %+v, %v", listing, err)
	}
	opened, _ := test.service.ReadFile(ctx, created.ID, "notes.md")
	saved, err := test.service.SaveFile(ctx, created.ID, "notes.md", api.SaveFileRequest{Content: "final", BaseRevision: opened.Revision})

	if err != nil || saved.Content != "final" {
		t.Fatalf("unexpected save %+v, %v", saved, err)
	}
}

func TestASaveOverAnAgentEditIsAConflict(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})
	path := filepath.Join(created.Cwd, "notes.md")
	os.WriteFile(path, []byte("draft"), 0o644)
	opened, _ := test.service.ReadFile(ctx, created.ID, "notes.md")
	os.WriteFile(path, []byte("agent edit"), 0o644)

	_, err := test.service.SaveFile(ctx, created.ID, "notes.md", api.SaveFileRequest{Content: "mine", BaseRevision: opened.Revision})

	var conflict *FileConflictError
	if !errors.As(err, &conflict) || conflict.Current.Content != "agent edit" {
		t.Fatalf("expected a conflict carrying the agent's version, got %v", err)
	}
}

func TestMissingFilesAndEscapesAreReported(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	ctx := context.Background()
	created, _ := test.service.CreateSession(ctx, api.CreateSessionRequest{Location: LocationScratch})

	_, missing := test.service.ReadFile(ctx, created.ID, "nope.txt")
	_, escape := test.service.ReadFile(ctx, created.ID, "../../etc/passwd")

	if !errors.Is(missing, store.ErrNotFound) {
		t.Fatalf("expected not found, got %v", missing)
	}
	expectProblem(t, escape, "outside the session folder")
}
