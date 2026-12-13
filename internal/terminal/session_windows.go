//go:build windows

package terminal

import (
	"os/exec"
	"strconv"
)

func prepareSession(command *exec.Cmd) {}

func hangUp(command *exec.Cmd) {}

func killSession(command *exec.Cmd) {
	if command.Process != nil {
		exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid)).Run()
	}
}
