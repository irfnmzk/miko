package kiro

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	whoamiTimeout         = 10 * time.Second
	unixInstallCommand    = "curl -fsSL https://cli.kiro.dev/install | bash"
	windowsInstallCommand = "irm 'https://cli.kiro.dev/install.ps1' | iex"
	signInCommand         = "kiro-cli login"
)

func (kiro *Kiro) Readiness(ctx context.Context) harness.Readiness {
	readiness := harness.Readiness{Name: harnessName, InstallCommand: installCommand(runtime.GOOS), SignInCommand: signInCommand}
	command, found := kiro.command()
	if !found {
		return readiness
	}
	readiness.Installed = true
	readiness.Account, readiness.SignedIn = whoami(ctx, command)
	return readiness
}

func installCommand(system string) string {
	if system == "windows" {
		return windowsInstallCommand
	}
	return unixInstallCommand
}

func (kiro *Kiro) command() (string, bool) {
	home, _ := os.UserHomeDir()
	return findCommand(kiro.options.Command, home, runtime.GOOS)
}

func findCommand(name string, home string, system string) (string, bool) {
	if found, err := exec.LookPath(name); err == nil {
		return found, true
	}
	if strings.ContainsAny(name, `/\`) {
		return name, false
	}
	for _, candidate := range knownLocations(name, home, system) {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, true
		}
	}
	return name, false
}

func knownLocations(name string, home string, system string) []string {
	if system == "windows" {
		executable := name + ".exe"
		return []string{
			filepath.Join(`C:\Program Files\Kiro-Cli`, executable),
			filepath.Join(home, ".local", "bin", executable),
		}
	}
	return []string{filepath.Join(home, ".local", "bin", name)}
}

func whoami(ctx context.Context, command string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, whoamiTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, command, "whoami", "--format", "json").Output()
	if err != nil {
		return "", false
	}
	return readWhoami(output)
}

func readWhoami(output []byte) (string, bool) {
	var session struct {
		AccountType string `json:"accountType"`
		Email       string `json:"email"`
	}
	if err := json.NewDecoder(bytes.NewReader(output)).Decode(&session); err != nil {
		return "", false
	}
	return session.Email, session.AccountType != ""
}
