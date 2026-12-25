package computer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func homeArchive(t *testing.T) *bytes.Buffer {
	t.Helper()
	var archive bytes.Buffer
	compressed := gzip.NewWriter(&archive)
	writer := tar.NewWriter(compressed)
	writer.WriteHeader(&tar.Header{Name: "home/", Typeflag: tar.TypeDir, Mode: 0o755})
	writer.WriteHeader(&tar.Header{Name: "home/notes.md", Mode: 0o644, Size: 5})
	writer.Write([]byte("hello"))
	writer.Close()
	compressed.Close()
	return &archive
}

func TestAnImportedHomeLeavesTheBotsFoldersOwnedByMiko(t *testing.T) {
	needsPOSIXShell(t)
	root := t.TempDir()
	tools := t.TempDir()
	chownLog := filepath.Join(root, "chown.log")
	os.WriteFile(filepath.Join(tools, "chown"), []byte("#!/bin/sh\necho \"$*\" >> "+chownLog+"\n"), 0o755)
	botsRoot := filepath.Join(root, "bots")
	folder := filepath.Join(botsRoot, "bot1")
	command := exec.Command("bash", "-c", importHomeScript, "miko-import", folder, botsRoot)
	command.Env = append(os.Environ(), "PATH="+tools+":"+os.Getenv("PATH"))
	command.Stdin = homeArchive(t)

	output, err := command.CombinedOutput()

	if err != nil {
		t.Fatalf("import: %v: %s", err, output)
	}
	notes, _ := os.ReadFile(filepath.Join(folder, "home", "notes.md"))
	calls, _ := os.ReadFile(chownLog)
	if string(notes) != "hello" {
		t.Fatalf("expected the home unpacked, got %q", notes)
	}
	expected := "miko:miko " + botsRoot + " " + folder + "\n-R miko:miko home\n"
	if string(calls) != expected {
		t.Fatalf("expected the bots folder, the bot's folder and its home handed to miko, got %q", calls)
	}
}

func TestARestoredGitRepositoryGetsItsEmptyFoldersBack(t *testing.T) {
	needsPOSIXShell(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	source := filepath.Join(t.TempDir(), "source.git")
	if output, err := exec.Command("git", "init", "--quiet", "--bare", source).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	var archive bytes.Buffer
	compressed := gzip.NewWriter(&archive)
	writer := tar.NewWriter(compressed)
	for _, name := range []string{"HEAD", "config"} {
		content, _ := os.ReadFile(filepath.Join(source, name))
		writer.WriteHeader(&tar.Header{Name: "home/project/.git/" + name, Mode: 0o644, Size: int64(len(content))})
		writer.Write(content)
	}
	writer.Close()
	compressed.Close()
	root, tools := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(tools, "chown"), []byte("#!/bin/sh\n"), 0o755)
	command := exec.Command("bash", "-c", importHomeScript, "miko-import", filepath.Join(root, "bot1"), root)
	command.Env = append(os.Environ(), "PATH="+tools+":"+os.Getenv("PATH"))
	command.Stdin = &archive

	output, err := command.CombinedOutput()

	if err != nil {
		t.Fatalf("import: %v: %s", err, output)
	}
	repository := filepath.Join(root, "bot1", "home", "project", ".git")
	if output, err := exec.Command("git", "--git-dir", repository, "rev-parse", "--git-dir").CombinedOutput(); err != nil {
		t.Fatalf("expected a working repository, got %v: %s", err, output)
	}
}
