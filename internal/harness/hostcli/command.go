package hostcli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Find(name string, home string, system string) (string, bool) {
	if found, err := exec.LookPath(name); err == nil {
		return found, true
	}
	if strings.ContainsAny(name, `/\`) {
		return name, false
	}
	executable := name
	if system == "windows" {
		executable += ".exe"
	}
	candidate := filepath.Join(home, ".local", "bin", executable)
	if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
		return candidate, true
	}
	return name, false
}
