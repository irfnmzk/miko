//go:build windows

package processtree

import (
	"os/exec"
	"strconv"

	"github.com/irfnmzk/miko/internal/console"
)

func Prepare(command *exec.Cmd) {
	console.HideWindow(command)
}

func Interrupt(command *exec.Cmd) {
	Kill(command)
}

func Kill(command *exec.Cmd) {
	if command.Process != nil {
		taskkill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
		console.HideWindow(taskkill)
		taskkill.Run()
	}
}
