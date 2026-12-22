package desktop

import (
	"log"
	"time"
)

const replacedProcessLimit = 2 * time.Minute

func WaitForReplacedProcess(pid int) {
	if pid <= 0 {
		return
	}
	if !waitForExit(pid, replacedProcessLimit) {
		log.Printf("miko %d is still running after %s; starting anyway", pid, replacedProcessLimit)
	}
}
