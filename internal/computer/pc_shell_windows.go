//go:build windows

package computer

import (
	"os/exec"
	"strconv"

	"github.com/irfnmzk/miko/internal/console"
)

func shellFor(line string) (string, []string) {
	command := powerShellCommand(powerShellProgram(LocalShell()), userCommandScript(line))
	return command[0], command[1:]
}

func LocalShell() string {
	if _, err := exec.LookPath(powerShellSeven); err == nil {
		return PowerShellSeven
	}
	return ""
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
