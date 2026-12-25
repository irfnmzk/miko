package home

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ignoreProgress(int64, int64) {}

func write(t *testing.T, root string, name string, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func saveInto(t *testing.T, home string, saved string, previous Manifest) (Manifest, []string) {
	t.Helper()
	var list bytes.Buffer
	WriteManifest(&list, previous)
	var stream bytes.Buffer
	if err := Save(home, &list, &stream); err != nil {
		t.Fatalf("save: %v", err)
	}
	sent := streamNames(t, stream.Bytes())
	current, err := Apply(bytes.NewReader(stream.Bytes()), saved, previous, 0, ignoreProgress)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	return current, sent
}

func streamNames(t *testing.T, stream []byte) []string {
	t.Helper()
	compressed, err := gzip.NewReader(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	archive := tar.NewReader(compressed)
	names := []string{}
	for {
		header, err := archive.Next()
		if err != nil {
			break
		}
		if header.Name != ManifestName {
			names = append(names, header.Name)
		}
	}
	return names
}

func TestASecondSaveSendsOnlyChangedFilesAndRemovesDeletedOnes(t *testing.T) {
	home, saved := t.TempDir(), t.TempDir()
	write(t, home, "pages/notes.md", "one")
	write(t, home, "skills/main.go", "package main")
	write(t, home, "skills/old.txt", "bye")
	first, sentFirst := saveInto(t, home, saved, Manifest{})

	write(t, home, "pages/notes.md", "one, two")
	os.Remove(filepath.Join(home, "skills", "old.txt"))
	second, sentSecond := saveInto(t, home, saved, first)

	if len(sentFirst) != 3 || strings.Join(sentSecond, ",") != "pages/notes.md" {
		t.Fatalf("expected 3 files then only pages/notes.md, got %v and %v", sentFirst, sentSecond)
	}
	if _, err := os.Stat(filepath.Join(saved, "skills", "old.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the deleted file should be gone from the saved copy")
	}
	content, _ := os.ReadFile(filepath.Join(saved, "pages/notes.md"))
	if string(content) != "one, two" || second.Bytes() != int64(len("one, two")+len("package main")) {
		t.Fatalf("unexpected saved copy %q, %d bytes", content, second.Bytes())
	}
}

func TestSymlinksAreKeptInTheListButNeverWrittenOnTheHost(t *testing.T) {
	home, saved := t.TempDir(), t.TempDir()
	write(t, home, "skills/real.txt", "x")
	os.Symlink("/etc/passwd", filepath.Join(home, "skills", "escape"))

	current, _ := saveInto(t, home, saved, Manifest{})

	if current["skills/escape"].Link != "/etc/passwd" {
		t.Fatalf("expected the link in the list, got %+v", current["skills/escape"])
	}
	if _, err := os.Lstat(filepath.Join(saved, "skills", "escape")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a symlink must not be created on the host")
	}
}

func TestASaveWithAPathOutsideTheFolderIsRefused(t *testing.T) {
	var stream bytes.Buffer
	compressed := gzip.NewWriter(&stream)
	archive := tar.NewWriter(compressed)
	archive.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "../outside", Size: 1, Mode: 0o644})
	archive.Write([]byte("x"))
	archive.Close()
	compressed.Close()
	parent := t.TempDir()
	saved := filepath.Join(parent, "saved")
	os.Mkdir(saved, 0o700)

	_, err := Apply(&stream, saved, Manifest{}, 0, ignoreProgress)

	if err == nil {
		t.Fatal("expected the entry refused")
	}
	if _, statErr := os.Stat(filepath.Join(parent, "outside")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("nothing may be written outside the saved folder")
	}
}

func TestASaveStopsAtTheStorageLeft(t *testing.T) {
	home, saved := t.TempDir(), t.TempDir()
	write(t, home, "pages/big.bin", strings.Repeat("x", 4096))
	var list, stream bytes.Buffer
	WriteManifest(&list, Manifest{})
	Save(home, &list, &stream)

	_, err := Apply(&stream, saved, Manifest{}, 1000, ignoreProgress)

	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("expected too large, got %v", err)
	}
}

func TestARestoreHoldsEveryFileWithItsTimeTheLinksAndTheMarker(t *testing.T) {
	home, saved := t.TempDir(), t.TempDir()
	write(t, home, "pages/notes.md", "hello")
	moment := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	os.Chtimes(filepath.Join(home, "pages/notes.md"), moment, moment)
	os.Symlink("notes.md", filepath.Join(home, "pages", "latest"))
	current, _ := saveInto(t, home, saved, Manifest{})

	var restore bytes.Buffer
	if err := WriteRestore(&restore, saved, current, 7, ignoreProgress); err != nil {
		t.Fatalf("restore: %v", err)
	}
	compressed, err := gzip.NewReader(&restore)
	if err != nil {
		t.Fatalf("the restore should be compressed: %v", err)
	}
	archive := tar.NewReader(compressed)
	found := map[string]*tar.Header{}
	contents := map[string]string{}
	for {
		header, err := archive.Next()
		if err != nil {
			break
		}
		var content bytes.Buffer
		content.ReadFrom(archive)
		found[header.Name] = header
		contents[header.Name] = content.String()
	}

	if contents["home/pages/notes.md"] != "hello" || !found["home/pages/notes.md"].ModTime.Equal(moment) {
		t.Fatalf("expected the file with its time, got %+v", found["home/pages/notes.md"])
	}
	if found["home/pages/latest"].Typeflag != tar.TypeSymlink || found["home/pages/latest"].Linkname != "notes.md" {
		t.Fatal("expected the symlink in the restore")
	}
	if contents["home/.miko-saved"] != "7\n" {
		t.Fatalf("expected the marker 7, got %q", contents["home/.miko-saved"])
	}
}

func TestOnlyCleanRelativePathsAreValid(t *testing.T) {
	for name, want := range map[string]bool{"a/b.txt": true, ".git/HEAD": true, "../x": false, "/etc/passwd": false, "a/../b": false, "": false, "a//b": false} {
		if ValidPath(name) != want {
			t.Errorf("ValidPath(%q) should be %v", name, want)
		}
	}
}
