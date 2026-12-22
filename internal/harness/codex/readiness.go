package codex

import (
	"context"
	"os/exec"
	"runtime"
	"time"

	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	statusTimeout         = 15 * time.Second
	unixInstallCommand    = "curl -fsSL https://chatgpt.com/codex/install.sh | CODEX_NON_INTERACTIVE=1 sh"
	windowsInstallCommand = "$env:CODEX_NON_INTERACTIVE='1'; irm https://chatgpt.com/codex/install.ps1 | iex"
	signInCommand         = "codex login"
)

type Status struct {
	Readiness harness.Readiness
	Plan      string
	Limits    []RateWindow
}

func (codex *Codex) Readiness(ctx context.Context) harness.Readiness {
	readiness := harness.Readiness{Name: harnessName, InstallCommand: installCommandFor(), SignInCommand: signInCommand}
	command, found := codex.command()
	if !found {
		return readiness
	}
	readiness.Installed = true
	readiness.SignedIn = codex.signedIn(ctx, command)
	return readiness
}

func (codex *Codex) signedIn(ctx context.Context, command string) bool {
	statusCtx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	run := exec.CommandContext(statusCtx, command, "login", "status")
	run.Env = codex.environment()
	console.HideWindow(run)
	return run.Run() == nil
}

func (codex *Codex) Status(ctx context.Context) Status {
	status := Status{Readiness: codex.Readiness(ctx)}
	if !status.Readiness.Installed || !status.Readiness.SignedIn {
		return status
	}
	server, err := codex.runningServer(ctx)
	if err != nil {
		return status
	}
	readCtx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var account accountResult
	if server.call(readCtx, methodAccountRead, map[string]any{}, &account) == nil && account.Account != nil {
		status.Readiness.Account = account.Account.Email
		status.Plan = account.Account.PlanType
	}
	var limits struct {
		RateLimits rateLimitSnapshot `json:"rateLimits"`
	}
	if server.call(readCtx, methodRateLimitsRead, nil, &limits) == nil {
		codex.limits.update(limits.RateLimits)
	}
	status.Limits = codex.limits.all()
	return status
}

func installCommandFor() string {
	if runtime.GOOS == "windows" {
		return windowsInstallCommand
	}
	return unixInstallCommand
}
