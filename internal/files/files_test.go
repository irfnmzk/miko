package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newFolder(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "src", "deep"), 0o755)
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	os.MkdirAll(filepath.Join(root, "node_modules", "left-pad"), 0o755)
	os.WriteFile(filepath.Join(root, "readme.md"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main\n"), 0o755)
	os.WriteFile(filepath.Join(root, "src", "deep", "notes.txt"), []byte("deep"), 0o644)
	os.WriteFile(filepath.Join(root, "node_modules", "left-pad", "index.js"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(root, "logo.png"), []byte{0x89, 'P', 'N', 'G', 0, 1, 2}, 0o644)
	return root
}

func TestListingShowsFoldersFirstAndHidesGit(t *testing.T) {
	root := newFolder(t)

	entries, err := List(root, "")
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	if strings.Join(names, ",") != "node_modules,src,logo.png,readme.md" {
		t.Fatalf("unexpected entries %v", names)
	}
	nested, _ := List(root, "src")
	if nested[0].Path != "src/deep" || !nested[0].IsDirectory || nested[1].Path != "src/main.go" {
		t.Fatalf("unexpected nested entries %+v", nested)
	}
}

func TestPathsCannotLeaveTheRoot(t *testing.T) {
	root := newFolder(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0o644)
	os.Symlink(outside, filepath.Join(root, "escape"))

	for _, relative := range []string{"../", "../../etc/passwd", "escape/secret", "src/../../x"} {
		if _, err := Read(root, relative); !errors.Is(err, ErrOutsideRoot) && !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected %q to be refused, got %v", relative, err)
		}
	}
	if _, err := Read(root, "escape/secret"); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("expected the symlink escape to be refused, got %v", err)
	}
}

func TestBinaryFilesAreReadOnly(t *testing.T) {
	root := newFolder(t)

	file, err := Read(root, "logo.png")
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	if file.Editable || file.Content != "" {
		t.Fatalf("expected a read-only binary file, got %+v", file)
	}
	if _, err := Write(root, "logo.png", "text", file.Revision); !errors.Is(err, ErrNotEditable) {
		t.Fatalf("expected ErrNotEditable, got %v", err)
	}
}

func TestWritingKeepsTheModeAndReturnsTheNewRevision(t *testing.T) {
	root := newFolder(t)
	opened, _ := Read(root, "src/main.go")

	saved, err := Write(root, "src/main.go", "package main\n\nfunc main() {}\n", opened.Revision)
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	content, _ := os.ReadFile(filepath.Join(root, "src", "main.go"))
	info, _ := os.Stat(filepath.Join(root, "src", "main.go"))
	if string(content) != saved.Content || saved.Revision == opened.Revision || info.Mode().Perm() != 0o755 {
		t.Fatalf("unexpected save result %+v, mode %v", saved, info.Mode())
	}
}

func TestAStaleSaveIsAConflict(t *testing.T) {
	root := newFolder(t)
	opened, _ := Read(root, "readme.md")
	os.WriteFile(filepath.Join(root, "readme.md"), []byte("changed by the agent"), 0o644)

	current, err := Write(root, "readme.md", "my edit", opened.Revision)

	if !errors.Is(err, ErrConflict) || current.Content != "changed by the agent" {
		t.Fatalf("expected a conflict with the current file, got %v and %+v", err, current)
	}
}

func TestTheIndexSkipsDependencyFolders(t *testing.T) {
	root := newFolder(t)

	paths, err := Index(context.Background(), root)
	if err != nil {
		t.Fatalf("index: %v", err)
	}

	if strings.Join(paths, ",") != "logo.png,readme.md,src/deep/notes.txt,src/main.go" {
		t.Fatalf("unexpected index %v", paths)
	}
}
