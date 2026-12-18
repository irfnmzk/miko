//go:build windows

package bot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runPowerShell(t *testing.T, folder string, script string) string {
	t.Helper()
	command := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	command.Dir = folder
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("powershell: %v\n%s", err, output)
	}
	return string(output)
}

func TestWindowsKeepsABotsHistoryInGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "skills", "notes"), 0o755)
	os.WriteFile(filepath.Join(home, "skills", "notes", "SKILL.md"), []byte("first"), 0o644)

	runPowerShell(t, home, windowsHistoryCommand)
	os.WriteFile(filepath.Join(home, "skills", "notes", "SKILL.md"), []byte("second"), 0o644)
	runPowerShell(t, home, windowsHistoryCommand)
	runPowerShell(t, home, windowsHistoryCommand)

	log, err := exec.Command("git", "--git-dir="+filepath.Join(home, ".miko-history"), "log", "--oneline").Output()
	if err != nil || strings.Count(strings.TrimSpace(string(log)), "\n") != 1 {
		t.Fatalf("expected two commits, got %q (%v)", log, err)
	}
}

func TestWindowsListsABotsSkills(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "skills", "deploy"), 0o755)
	os.WriteFile(filepath.Join(home, "skills", "deploy", "SKILL.md"), []byte("---\nname: deploy\ndescription: \"Use when shipping.\"\n---\n# Steps\n"), 0o644)

	entries := parseSkillListing(runPowerShell(t, home, windowsSkillsLine()))

	if len(entries) != 1 || entries[0].name != "deploy" || !strings.Contains(entries[0].description, "shipping") {
		t.Fatalf("entries = %+v", entries)
	}
}

func windowsSkillsLine() string {
	return fmt.Sprintf(windowsSkillsTemplate, skillsFolder, skillFileName, skillRecordSeparator, skillsFolder, skillFileName, skillRecordSeparator, skillHeaderLines)
}
