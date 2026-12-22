package desktop

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

func TestWaitingForAProcessThatAlreadyEndedReturnsAtOnce(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^$")
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}

	if !waitForExit(command.Process.Pid, time.Second) {
		t.Fatal("waited for a process that has ended")
	}
}

func TestWaitingForThisProcessTimesOut(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a process can't wait on itself on Windows")
	}

	if waitForExit(os.Getpid(), 300*time.Millisecond) {
		t.Fatal("this process counted as ended")
	}
}
