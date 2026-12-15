package desktop

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheAppKeepsItsLogInItsHome(t *testing.T) {
	home := t.TempDir()
	stop, err := logToHome(home)
	if err != nil {
		t.Fatalf("log to home: %v", err)
	}

	log.Printf("connect this device: refused")
	stop()

	content, _ := os.ReadFile(filepath.Join(home, logFile))
	if !strings.Contains(string(content), "connect this device: refused") {
		t.Fatalf("expected the line in desktop.log, got %q", content)
	}
}
