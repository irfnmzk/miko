package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newFolder(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "src"), 0o755)
	os.WriteFile(filepath.Join(root, "readme.md"), []byte("hello"), 0o644)
	return root
}

func TestPathsCannotLeaveTheRoot(t *testing.T) {
	root := newFolder(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0o644)
	os.Symlink(outside, filepath.Join(root, "escape"))

	for _, relative := range []string{"../", "../../etc/passwd", "escape/secret", "src/../../x"} {
		if _, _, err := Open(root, relative); !errors.Is(err, ErrOutsideRoot) && !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected %q to be refused, got %v", relative, err)
		}
	}
	if _, _, err := Open(root, "escape/secret"); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("expected the symlink escape to be refused, got %v", err)
	}
}

func TestOpeningAFolderIsRefused(t *testing.T) {
	root := newFolder(t)

	if _, _, err := Open(root, "src"); !errors.Is(err, ErrIsDirectory) {
		t.Fatalf("expected a folder to be refused, got %v", err)
	}
}

func TestOpeningAFileReturnsItsContent(t *testing.T) {
	root := newFolder(t)

	file, info, err := Open(root, "readme.md")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer file.Close()
	if info.Size() != 5 {
		t.Fatalf("unexpected size %d", info.Size())
	}
}
