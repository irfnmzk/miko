//go:build !windows

package computer

import (
	"os/exec"
	"syscall"
)

func shellFor(line string) (string, []string) {
	if _, err := exec.LookPath("bash"); err == nil {
		return "bash", []string{"-c", line}
	}
	return "sh", []string{"-c", line}
}

func LocalShell() string {
	return ""
}

func startOwnProcessGroup(command *exec.Cmd) {
	if command.SysProcAttr == nil {
		command.SysProcAttr = &syscall.SysProcAttr{}
	}
	command.SysProcAttr.Setpgid = true
}

func killProcessTree(command *exec.Cmd) {
	if command.Process != nil {
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
}
