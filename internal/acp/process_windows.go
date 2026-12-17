//go:build windows

package acp

import (
	"os/exec"
	"strconv"

	"github.com/irfnmzk/miko/internal/console"
)

func prepareProcessGroup(command *exec.Cmd) {
	console.HideWindow(command)
}

func interruptProcessGroup(command *exec.Cmd) {
	killProcessGroup(command)
}

func killProcessGroup(command *exec.Cmd) {
	if command.Process != nil {
		taskkill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
		console.HideWindow(taskkill)
		taskkill.Run()
	}
}
