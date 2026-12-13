//go:build unix

package terminal

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

func prepareSession(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
}

func hangUp(command *exec.Cmd) {
	if command.Process != nil {
		syscall.Kill(-command.Process.Pid, syscall.SIGHUP)
	}
}

func killSession(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	sessionID := command.Process.Pid
	syscall.Kill(-sessionID, syscall.SIGKILL)
	for _, pid := range sessionMembers(sessionID) {
		syscall.Kill(pid, syscall.SIGKILL)
	}
}

func sessionMembers(sessionID int) []int {
	output, err := exec.Command("pgrep", "-s", strconv.Itoa(sessionID)).Output()
	if err != nil {
		return nil
	}
	var pids []int
	for _, field := range strings.Fields(string(output)) {
		if pid, err := strconv.Atoi(field); err == nil && pid > 1 {
			pids = append(pids, pid)
		}
	}
	return pids
}
