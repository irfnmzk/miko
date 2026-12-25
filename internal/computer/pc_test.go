//go:build !windows

package computer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const pcTestBot = "0123456789abcdef01234567"

func newTestPC(t *testing.T) (*Computer, string, string) {
	hostRoot := t.TempDir()
	pc := New(Options{PC: true, PCRoot: PCDataFolder("local"), PCBase: t.TempDir(), HostRoot: hostRoot})
	botHome, err := pc.UseBotFolderOnPC(context.Background(), pcTestBot, "Scout")
	if err != nil {
		t.Fatalf("give the bot a folder: %v", err)
	}
	return pc, hostRoot, botHome
}

func TestAPCKeepsABotsFilesUnderItsOwnBotsFolder(t *testing.T) {
	pc, hostRoot, botHome := newTestPC(t)
	hostPath := filepath.Join(hostRoot, pcTestBot, "home", "notes.md")
	if err := pc.WriteFile(context.Background(), hostPath, strings.NewReader("hello")); err != nil {
		t.Fatal(err)
	}
	onDisk, err := os.ReadFile(filepath.Join(botHome, "notes.md"))
	if err != nil || string(onDisk) != "hello" {
		t.Fatalf("file on the pc = %q, %v", onDisk, err)
	}
	content, err := pc.ReadFile(context.Background(), hostPath)
	if err != nil || string(content) != "hello" {
		t.Fatalf("read back = %q, %v", content, err)
	}
}

func TestAPCSaysWhenAFileIsMissing(t *testing.T) {
	pc, hostRoot, _ := newTestPC(t)
	_, err := pc.ReadFile(context.Background(), filepath.Join(hostRoot, pcTestBot, "home", "missing.md"))
	if !errors.Is(err, harness.ErrFileNotFound) {
		t.Fatalf("err = %v, want file not found", err)
	}
}

func TestAPCRunsACommandInTheBotsHomeWithItsID(t *testing.T) {
	pc, hostRoot, botHome := newTestPC(t)
	run, err := pc.Start(context.Background(), harness.MachineCommand{
		Line:      `echo "$PWD $MIKO_BOT_ID $GREETING"`,
		Directory: filepath.Join(hostRoot, pcTestBot, "home"),
		Secrets:   []string{"GREETING=hi"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if run.ExitCode() != 0 {
		t.Fatalf("exit %d: %s", run.ExitCode(), run.Output())
	}
	want := botHome + " " + pcTestBot + " hi"
	if got := strings.TrimSpace(string(run.Output())); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestKillingARunOnAPCStopsItsWholeProcessTree(t *testing.T) {
	pc, hostRoot, _ := newTestPC(t)
	run, err := pc.Start(context.Background(), harness.MachineCommand{Line: "sleep 30 & sleep 30", Directory: filepath.Join(hostRoot, pcTestBot, "home")})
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
	case <-time.After(5 * time.Second):
		t.Fatal("the run kept going after kill")
	}
}

func TestAPCHasNoSavedHome(t *testing.T) {
	pc, _, _ := newTestPC(t)
	if err := pc.SaveHome(context.Background(), pcTestBot, nil, 0, nil); !errors.Is(err, ErrNotOnPC) {
		t.Fatalf("save err = %v", err)
	}
}

func TestAWindowsPCRunsCommandsInPowerShellInTheBotsFolder(t *testing.T) {
	remote := agentPC{system: "windows"}
	arguments := remote.runArguments(pcCommand{line: "Get-ChildItem", directory: `C:\Users\me/miko/vps/bots/b1/home`, environment: []string{"MIKO_BOT_ID=b1", "NOTE=it's"}})
	script := arguments[len(arguments)-1]
	if arguments[0] != "powershell.exe" || !strings.Contains(script, "$env:NOTE = 'it''s';") || !strings.Contains(script, `Set-Location -LiteralPath 'C:\Users\me/miko/vps/bots/b1/home'; Get-ChildItem`) {
		t.Fatalf("arguments = %q", arguments)
	}
}

func TestALinuxPCRunsCommandsInBashInTheBotsFolder(t *testing.T) {
	remote := agentPC{system: "linux"}
	arguments := remote.runArguments(pcCommand{line: "ls", directory: "/home/me/miko/vps/bots/b1/home", environment: []string{"MIKO_BOT_ID=b1"}})
	want := []string{"env", "MIKO_BOT_ID=b1", "bash", "-c", unixRunScript, "miko-run", "/home/me/miko/vps/bots/b1/home", "ls"}
	if strings.Join(arguments, "|") != strings.Join(want, "|") {
		t.Fatalf("arguments = %q", arguments)
	}
}

func TestTheBrowserOnAPCDrivesMikosOwnProfileForEachBot(t *testing.T) {
	pc, hostRoot, _ := newTestPC(t)
	folder := pc.options.PCRoot
	os.MkdirAll(filepath.Join(folder, "tools"), 0o755)
	os.WriteFile(filepath.Join(folder, "tools", "agent-browser"), []byte("#!/bin/sh\necho \"driver $*\"\n"), 0o755)
	port := pcBrowserPort(folder)
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Skipf("port %d is busy: %v", port, err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { writer.Write([]byte("{}")) })}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })

	run, err := pc.Start(context.Background(), harness.MachineCommand{Line: "browser open https://example.com", Directory: filepath.Join(hostRoot, pcTestBot, "home")})
	if err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf("driver --cdp %d --session %s open https://example.com", port, pcTestBot)
	if run.ExitCode() != 0 || strings.TrimSpace(string(run.Output())) != want {
		t.Fatalf("exit %d, output %q; want %q", run.ExitCode(), run.Output(), want)
	}
}

func TestTheBrowserFunctionOnlyJoinsCommandsThatUseIt(t *testing.T) {
	pc, _, _ := newTestPC(t)
	if pc.withPCBrowser("ls -la") != "ls -la" {
		t.Fatal("a plain command got the browser function")
	}
	windows := New(Options{PC: true, PCRoot: `C:\Users\me\miko\.miko\local`, PCSystem: "windows", SSH: &SSHTarget{}})
	script := windows.withPCBrowser("browser snapshot")
	if !strings.Contains(script, "function browser {") || !strings.Contains(script, `'C:\Users\me\miko\.miko\local\browser'`) || strings.Count(script, "$agent = ") != 1 || !strings.HasSuffix(script, "browser snapshot") {
		t.Fatalf("script = %q", script)
	}
}

func newRemoteWindowsPC(t *testing.T) (*Computer, string) {
	hostRoot := t.TempDir()
	options := Options{PC: true, PCRoot: `C:\Users\me\Documents\miko\.miko\example`, HostRoot: hostRoot, PCSystem: "windows", SSH: &SSHTarget{}}
	pc := New(options)
	pc.pcBots.set(pcTestBot, `C:\Users\me\Documents\miko\Scout`)
	return pc, hostRoot
}

func TestARemoteWindowsPCKnowsWhichBotACommandRunsFor(t *testing.T) {
	pc, _ := newRemoteWindowsPC(t)
	botID, found := pc.botOfPCPath(`C:\Users\me\Documents\miko\Scout\threads`)
	if !found || botID != pcTestBot {
		t.Fatalf("bot = %q, found = %v", botID, found)
	}
}

func TestARemoteWindowsPCRunsInAWindowsFolderTheBotNamed(t *testing.T) {
	pc, hostRoot := newRemoteWindowsPC(t)
	joinedByTheHarness := filepath.Join(hostRoot, pcTestBot, "home") + `/C:\Users\me`
	path, err := pc.pcPath(joinedByTheHarness)
	if err != nil || path != `C:\Users\me` {
		t.Fatalf("path = %q, err = %v", path, err)
	}
}

func TestARemoteWindowsPCMapsTheBotsHomeToItsWindowsFolder(t *testing.T) {
	pc, hostRoot := newRemoteWindowsPC(t)
	path, err := pc.pcPath(filepath.Join(hostRoot, pcTestBot, "home"))
	want := `C:\Users\me\Documents\miko\Scout`
	if err != nil || path != want {
		t.Fatalf("path = %q, err = %v", path, err)
	}
}

func TestAPCCommandFinishesWhenAChildItLeftBehindKeepsItsOutputOpen(t *testing.T) {
	pc, hostRoot, _ := newTestPC(t)
	began := time.Now()
	run, err := pc.Start(context.Background(), harness.MachineCommand{
		Line:      `sleep 6 & echo started`,
		Directory: filepath.Join(hostRoot, pcTestBot, "home"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Fatalf("the command took %s", took)
	}
	if run.ExitCode() != 0 || strings.TrimSpace(string(run.Output())) != "started" {
		t.Fatalf("exit %d: %s", run.ExitCode(), run.Output())
	}
}
