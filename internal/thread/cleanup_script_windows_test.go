//go:build windows

package thread

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestWindowsCleanUpKeepsOnlyTheThreadsPages(t *testing.T) {
	home := t.TempDir()
	folder := filepath.Join(home, "threads", "t1")
	os.MkdirAll(filepath.Join(folder, "pages"), 0o755)
	os.MkdirAll(filepath.Join(folder, "scratch"), 0o755)
	os.WriteFile(filepath.Join(folder, "pages", "report.html"), []byte("report"), 0o644)
	os.WriteFile(filepath.Join(folder, "scratch", "notes.txt"), []byte("notes"), 0o644)

	command := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", cleanUpWindowsLine(folder, []string{"pages/report.html", "missing.html"}))
	command.Dir = home
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("clean up: %v\n%s", err, output)
	}

	kept, err := os.ReadFile(filepath.Join(folder, "pages", "report.html"))
	if err != nil || string(kept) != "report" {
		t.Fatalf("page = %q, %v", kept, err)
	}
	if _, err := os.Stat(filepath.Join(folder, "scratch")); !os.IsNotExist(err) {
		t.Fatalf("scratch work was kept: %v", err)
	}
}
