package computer

import (
	"runtime"
	"testing"
)

func needsPOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake container runs its commands in a POSIX shell, which Windows lacks")
	}
}
