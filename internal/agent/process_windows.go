//go:build windows

package agent

import (
	"os/exec"
	"strconv"
	"syscall"
)

const createNoWindow = 0x08000000

func prepareProcessGroup(command *exec.Cmd) {
	hideWindow(command)
}

func killProcessGroup(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	taskkill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
	hideWindow(taskkill)
	taskkill.Run()
}

func hideWindow(command *exec.Cmd) {
	if command.SysProcAttr == nil {
		command.SysProcAttr = &syscall.SysProcAttr{}
	}
	command.SysProcAttr.HideWindow = true
	command.SysProcAttr.CreationFlags |= createNoWindow
}
