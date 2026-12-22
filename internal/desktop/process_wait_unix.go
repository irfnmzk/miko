//go:build !windows

package desktop

import (
	"errors"
	"syscall"
	"time"
)

const exitPollInterval = 200 * time.Millisecond

func waitForExit(pid int, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return true
		}
		time.Sleep(exitPollInterval)
	}
	return false
}
