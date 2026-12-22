//go:build windows

package desktop

import (
	"os"
	"time"
)

func waitForExit(pid int, limit time.Duration) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	exited := make(chan struct{})
	go func() {
		process.Wait()
		close(exited)
	}()
	select {
	case <-exited:
		return true
	case <-time.After(limit):
		return false
	}
}
