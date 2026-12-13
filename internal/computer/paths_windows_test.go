package computer

import "testing"

func TestWindowsBotFoldersMapIntoTheComputer(t *testing.T) {
	computer := New(Options{HostRoot: `C:\Users\me\.miko\bots`})
	cases := map[string]string{
		`C:\Users\me\.miko\bots\abc\home\notes.md`: "/home/miko/bots/abc/home/notes.md",
		`C:/Users/me/.miko/bots/abc/home`:          "/home/miko/bots/abc/home",
		"/etc/hostname":                            "/etc/hostname",
	}
	for hostPath, expected := range cases {
		boxPath, err := computer.BoxPath(hostPath)
		if err != nil || boxPath != expected {
			t.Errorf("%s: expected %s, got %s (%v)", hostPath, expected, boxPath, err)
		}
	}
	if _, err := computer.BoxPath(`D:\elsewhere\file.txt`); err == nil {
		t.Error("expected a Windows path outside the bots folder to be refused")
	}
}
