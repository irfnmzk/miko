package claude

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	statusTimeout         = 15 * time.Second
	unixInstallCommand    = "curl -fsSL https://claude.ai/install.sh | bash"
	windowsInstallCommand = "irm https://claude.ai/install.ps1 | iex"
	signInCommand         = "claude auth login"
)

type authStatus struct {
	LoggedIn         bool   `json:"loggedIn"`
	Email            string `json:"email"`
	SubscriptionType string `json:"subscriptionType"`
	AuthMethod       string `json:"authMethod"`
}

func (claude *Claude) Readiness(ctx context.Context) harness.Readiness {
	readiness := harness.Readiness{Name: harnessName, InstallCommand: installCommandFor(), SignInCommand: signInCommand}
	command, found := claude.command()
	if !found {
		return readiness
	}
	readiness.Installed = true
	status, err := claude.authStatus(ctx, command)
	if err != nil {
		return readiness
	}
	readiness.SignedIn = status.LoggedIn
	readiness.Account = status.Email
	return readiness
}

func (claude *Claude) authStatus(ctx context.Context, command string) (authStatus, error) {
	statusCtx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	run := exec.CommandContext(statusCtx, command, "auth", "status", "--json")
	run.Env = claude.environment()
	console.HideWindow(run)
	output, err := run.Output()
	var status authStatus
	if jsonErr := json.Unmarshal(output, &status); jsonErr != nil {
		if err != nil {
			return authStatus{}, err
		}
		return authStatus{}, jsonErr
	}
	return status, nil
}

func installCommandFor() string {
	if runtime.GOOS == "windows" {
		return windowsInstallCommand
	}
	return unixInstallCommand
}

func findCommand(name string, home string, system string) (string, bool) {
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
