//go:build windows

package console

import (
	"os/exec"
	"testing"
)

func TestHideWindowStartsTheCommandWithoutAConsoleWindow(t *testing.T) {
	command := exec.Command("cmd", "/c", "exit")
	HideWindow(command)
	if !command.SysProcAttr.HideWindow {
		t.Fatal("HideWindow is not set")
	}
	if command.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatal("CREATE_NO_WINDOW is not set")
	}
}
