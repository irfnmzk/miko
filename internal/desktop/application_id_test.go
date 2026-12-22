package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheLinuxDesktopFileIsNamedAfterTheApplicationID(t *testing.T) {
	entry, err := os.ReadFile(filepath.Join("..", "..", "deploy", "linux", linuxApplicationID+".desktop"))
	if err != nil {
		t.Fatalf("read desktop file: %v", err)
	}
	if !strings.Contains(string(entry), "\nStartupWMClass="+linuxApplicationID+"\n") {
		t.Errorf("desktop file has no StartupWMClass=%s", linuxApplicationID)
	}
}

func TestThePackageInstallsTheDesktopFileUnderTheApplicationID(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "..", "deploy", "linux", "nfpm.yaml"))
	if err != nil {
		t.Fatalf("read nfpm.yaml: %v", err)
	}
	want := "dst: /usr/share/applications/" + linuxApplicationID + ".desktop"
	if !strings.Contains(string(config), want) {
		t.Errorf("nfpm.yaml does not install %q", want)
	}
}
