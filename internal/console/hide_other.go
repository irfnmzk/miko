//go:build !windows

package console

import "os/exec"

func HideWindow(command *exec.Cmd) {}
