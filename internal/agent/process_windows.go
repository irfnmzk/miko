//go:build windows

package agent

import (
	"os/exec"
	"strconv"
)

func prepareProcessGroup(command *exec.Cmd) {}

func killProcessGroup(command *exec.Cmd) {
	if command.Process != nil {
		exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid)).Run()
	}
}
