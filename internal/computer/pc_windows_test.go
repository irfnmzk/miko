//go:build windows

package computer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const windowsTestBot = "0123456789abcdef01234567"

func newWindowsTestPC(t *testing.T) (*Computer, string, string) {
	hostRoot := t.TempDir()
	pc := New(Options{PC: true, PCRoot: PCDataFolder("local"), PCBase: t.TempDir(), HostRoot: hostRoot})
	botHome, err := pc.UseBotFolderOnPC(context.Background(), windowsTestBot, "Scout")
	if err != nil {
		t.Fatalf("give the bot a folder: %v", err)
	}
	return pc, hostRoot, botHome
}

func runOnWindowsPC(t *testing.T, pc *Computer, hostRoot string, command harness.MachineCommand) harness.MachineProcess {
	t.Helper()
	command.Directory = filepath.Join(hostRoot, windowsTestBot, "home")
	run, err := pc.Start(context.Background(), command)
	if err != nil {
		t.Fatalf("start %q: %v", command.Line, err)
	}
	select {
	case <-run.Done():
	case <-time.After(30 * time.Second):
		t.Fatalf("%q didn't finish", command.Line)
	}
	return run
}

func TestAWindowsPCKeepsABotsFilesUnderItsBotsFolder(t *testing.T) {
	pc, hostRoot, botHome := newWindowsTestPC(t)
	hostPath := filepath.Join(hostRoot, windowsTestBot, "home", "notes.md")
	if err := pc.WriteFile(context.Background(), hostPath, strings.NewReader("héllo")); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(filepath.Join(botHome, "notes.md"))
	if err != nil || string(onDisk) != "héllo" {
		t.Fatalf("file = %q, %v", onDisk, err)
	}
}

func TestAWindowsPCRunsPowerShellInTheBotsFolderWithItsIDAndSecrets(t *testing.T) {
	pc, hostRoot, botHome := newWindowsTestPC(t)
	run := runOnWindowsPC(t, pc, hostRoot, harness.MachineCommand{
		Line:    `Write-Output "$((Get-Location).Path)|$env:MIKO_BOT_ID|$env:GREETING|héllo"`,
		Secrets: []string{"GREETING=hi"},
	})
	want := botHome + "|" + windowsTestBot + "|hi|héllo"
	if run.ExitCode() != 0 || strings.TrimSpace(string(run.Output())) != want {
		t.Fatalf("exit %d, output %q; want %q", run.ExitCode(), run.Output(), want)
	}
}

func TestAWindowsPCReportsANativeCommandsExitCode(t *testing.T) {
	pc, hostRoot, _ := newWindowsTestPC(t)
	run := runOnWindowsPC(t, pc, hostRoot, harness.MachineCommand{Line: "cmd /c exit 3"})
	if run.ExitCode() != 3 {
		t.Fatalf("exit %d, want 3: %s", run.ExitCode(), run.Output())
	}
}

func TestKillingARunOnAWindowsPCStopsIt(t *testing.T) {
	pc, hostRoot, _ := newWindowsTestPC(t)
	run, err := pc.Start(context.Background(), harness.MachineCommand{Line: "Start-Sleep -Seconds 60", Directory: filepath.Join(hostRoot, windowsTestBot, "home")})
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() {
		run.Kill()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(15 * time.Second):
		t.Fatal("the run kept going after kill")
	}
}

func TestBotsOnAWindowsPCWorkUnderDocuments(t *testing.T) {
	base, err := PCBaseFolder()
	if err != nil || filepath.Base(base) != "Documents" && !strings.Contains(strings.ToLower(base), "documents") {
		t.Fatalf("base folder = %q, %v", base, err)
	}
}
