//go:build windows

package acp

import (
	"os/exec"
	"strconv"
)

func prepareProcessGroup(command *exec.Cmd) {}

func interruptProcessGroup(command *exec.Cmd) {
	killProcessGroup(command)
}

func killProcessGroup(command *exec.Cmd) {
	if command.Process != nil {
		exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid)).Run()
	}
}
