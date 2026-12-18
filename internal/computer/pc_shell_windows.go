//go:build windows

package computer

import (
	"os/exec"
	"strconv"

	"github.com/irfnmzk/miko/internal/console"
)

func shellFor(line string) (string, []string) {
	return "powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", line}
}

func startOwnProcessGroup(command *exec.Cmd) {}

func killProcessTree(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	taskkill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
	console.HideWindow(taskkill)
	taskkill.Run()
}
