//go:build desktop && !windows

package desktop

import (
	"context"
	"log"
	"os"
	"os/exec"
	"time"
)

const shellEnvironmentLimit = 10 * time.Second

func loadShellEnvironment() {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	ctx, cancel := context.WithTimeout(context.Background(), shellEnvironmentLimit)
	defer cancel()
	output, err := exec.CommandContext(ctx, shell, "-ilc", "printf '%s\\0' "+environmentMarker+"; env -0").Output()
	if err != nil && len(output) == 0 {
		log.Printf("read the login shell's environment: %v", err)
		return
	}
	for name, value := range environmentAfterMarker(output) {
		os.Setenv(name, value)
	}
}
