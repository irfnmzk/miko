package kiro

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKiroIsFoundInItsInstallFolderWhenThePathMissesIt(t *testing.T) {
	home := t.TempDir()
	installed := filepath.Join(home, ".local", "bin", "kiro-cli-test-only")
	os.MkdirAll(filepath.Dir(installed), 0o755)
	os.WriteFile(installed, []byte("#!/bin/sh\n"), 0o755)

	found, ok := findCommand("kiro-cli-test-only", home, "linux")
	_, missing := findCommand("kiro-cli-test-only", t.TempDir(), "linux")

	if !ok || found != installed {
		t.Fatalf("expected %s, got %s (%v)", installed, found, ok)
	}
	if missing {
		t.Fatal("expected no kiro in an empty home")
	}
}

func TestAnExplicitPathIsNeverSearchedElsewhere(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".local", "bin"), 0o755)
	os.WriteFile(filepath.Join(home, ".local", "bin", "kiro-cli"), nil, 0o755)

	found, ok := findCommand("/nowhere/kiro-cli", home, "linux")

	if ok || found != "/nowhere/kiro-cli" {
		t.Fatalf("expected the explicit path kept and missing, got %s (%v)", found, ok)
	}
}

func TestWhoamiIsReadFromItsFirstJSONObject(t *testing.T) {
	output := []byte("{\"accountType\":\"BuilderId\",\"email\":\"someone@example.com\"}\n\nProfile:\nKiroProfile\n")

	account, signedIn := readWhoami(output)
	_, signedOut := readWhoami([]byte("Not logged in\n"))

	if !signedIn || account != "someone@example.com" {
		t.Fatalf("expected a signed-in account, got %q (%v)", account, signedIn)
	}
	if signedOut {
		t.Fatal("expected plain text to mean signed out")
	}
}

func TestTheInstallCommandFollowsTheSystem(t *testing.T) {
	if installCommand("windows") != windowsInstallCommand || installCommand("darwin") != unixInstallCommand || installCommand("linux") != unixInstallCommand {
		t.Fatal("unexpected install commands")
	}
}
