package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAFirstLaunchAsksWhereMikoRuns(t *testing.T) {
	if mode := chosenMode(savedSettings{}, t.TempDir()); mode != "" {
		t.Fatalf("expected no mode yet, got %q", mode)
	}
}

func TestAnAppThatAlreadyHasAWorkspaceKeepsRunningItHere(t *testing.T) {
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "miko.db"), nil, 0o600)

	if mode := chosenMode(savedSettings{Port: 7420}, home); mode != modeLocal {
		t.Fatalf("expected local, got %q", mode)
	}
}

func TestAChosenServerIsKept(t *testing.T) {
	saved := savedSettings{Mode: modeServer, Server: "https://miko.example.ts.net"}

	if mode := chosenMode(saved, t.TempDir()); mode != modeServer {
		t.Fatalf("expected server, got %q", mode)
	}
	if mode := chosenMode(savedSettings{Mode: modeServer}, t.TempDir()); mode != "" {
		t.Fatalf("expected a server mode without a server to ask again, got %q", mode)
	}
}

func TestThePairingLinkNamesTheServer(t *testing.T) {
	server, err := serverOfLink(" https://miko.example.ts.net/pair#code=abc ")
	if err != nil || server != "https://miko.example.ts.net" {
		t.Fatalf("expected the server origin, got %q, %v", server, err)
	}
	for _, link := range []string{"miko.example.ts.net/pair#code=abc", "https://miko.example.ts.net/", "file:///etc/passwd#code=x", "javascript:alert(1)#code=x"} {
		if _, err := serverOfLink(link); err == nil {
			t.Fatalf("expected %q to be refused", link)
		}
	}
}

func TestOnlyPagesFromMikoMayControlTheWindow(t *testing.T) {
	if !pageOf("https://miko.example.ts.net/bots/1", "https://miko.example.ts.net") {
		t.Fatal("expected the server's page to be trusted")
	}
	for _, page := range []string{"https://miko.example.ts.net.evil.com/", "https://evil.com/", "http://miko.example.ts.net/"} {
		if pageOf(page, "https://miko.example.ts.net") {
			t.Fatalf("expected %q not to be trusted", page)
		}
	}
	if pageOf("https://evil.com/", "") {
		t.Fatal("expected no origin to trust nothing")
	}
}
