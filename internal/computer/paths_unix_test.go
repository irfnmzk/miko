//go:build unix

package computer

import (
	"path/filepath"
	"testing"
)

func TestBotFoldersMapIntoTheComputer(t *testing.T) {
	computer := New(Options{HostRoot: filepath.FromSlash("/home/user/.miko/bots")})
	cases := map[string]string{
		"/home/user/.miko/bots/abc/home/notes.md": "/home/miko/bots/abc/home/notes.md",
		"/home/user/.miko/bots":                   "/home/miko/bots",
		"/etc/hostname":                           "/etc/hostname",
		"/home/user/.miko/bots/../secret":         "/home/user/.miko/secret",
	}
	for hostPath, expected := range cases {
		boxPath, err := computer.BoxPath(filepath.FromSlash(hostPath))
		if err != nil || boxPath != expected {
			t.Errorf("%s: expected %s, got %s (%v)", hostPath, expected, boxPath, err)
		}
	}
	if _, err := computer.BoxPath("notes.md"); err == nil {
		t.Error("expected a relative path to be refused")
	}
}
