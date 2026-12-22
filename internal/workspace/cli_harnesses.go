package workspace

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/antigravity"
	"github.com/irfnmzk/miko/internal/harness/claude"
	"github.com/irfnmzk/miko/internal/harness/codex"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
	"github.com/irfnmzk/miko/internal/mcp"
)

type cliHarnesses struct {
	claude      *claude.Claude
	codex       *codex.Codex
	antigravity *antigravity.Antigravity
}

func (workspace *Workspace) startCLIHarnesses(home string, listener harness.Listener, servedTools *machinetools.Served) (cliHarnesses, error) {
	claudeLogs, err := workspace.openHarnessLog(home, "claude.log")
	if err != nil {
		return cliHarnesses{}, err
	}
	codexLogs, err := workspace.openHarnessLog(home, "codex.log")
	if err != nil {
		return cliHarnesses{}, err
	}
	antigravityLogs, err := workspace.openHarnessLog(home, "antigravity.log")
	if err != nil {
		return cliHarnesses{}, err
	}
	started := cliHarnesses{
		claude: claude.New(claude.Options{
			Home:             filepath.Join(home, "claude"),
			Logs:             claudeLogs,
			Listener:         listener,
			ToolServer:       servedTools.ToolServer,
			ForgetToolServer: servedTools.Forget,
		}),
		codex: codex.New(codex.Options{
			Home:             filepath.Join(home, "codex"),
			Logs:             codexLogs,
			Listener:         listener,
			ToolServer:       servedTools.ToolServer,
			ForgetToolServer: servedTools.Forget,
		}),
		antigravity: antigravity.New(antigravity.Options{
			Home:             filepath.Join(home, "antigravity"),
			Logs:             antigravityLogs,
			Listener:         listener,
			ToolServer:       servedTools.ToolServer,
			ForgetToolServer: servedTools.Forget,
		}),
	}
	for _, agent := range started.all() {
		closing := agent
		workspace.onRelease(func() { closing.Close(context.Background()) })
	}
	return started, nil
}

func (started cliHarnesses) all() []harness.Harness {
	return []harness.Harness{started.claude, started.codex, started.antigravity}
}

func (started cliHarnesses) statuses() map[string]func(ctx context.Context) api.CLIStatus {
	return map[string]func(ctx context.Context) api.CLIStatus{
		started.claude.ID():      claudeStatus(started.claude),
		started.codex.ID():       codexStatus(started.codex),
		started.antigravity.ID(): antigravityStatus(started.antigravity),
	}
}

func (workspace *Workspace) openHarnessLog(home string, name string) (io.Writer, error) {
	logs, err := os.OpenFile(filepath.Join(home, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	workspace.onRelease(func() { logs.Close() })
	return logs, nil
}

func toolResolver(resolvers ...mcp.Resolver) mcp.Resolver {
	return func(token string) (mcp.Toolbox, bool) {
		for _, resolve := range resolvers {
			if toolbox, found := resolve(token); found {
				return toolbox, true
			}
		}
		return nil, false
	}
}

func statusFrom(readiness harness.Readiness, plan string, limits []api.CLILimit) api.CLIStatus {
	sort.Slice(limits, func(left, right int) bool { return limits[left].Kind < limits[right].Kind })
	return api.CLIStatus{
		Installed:      readiness.Installed,
		SignedIn:       readiness.SignedIn,
		Account:        readiness.Account,
		Plan:           plan,
		InstallCommand: readiness.InstallCommand,
		SignInCommand:  readiness.SignInCommand,
		Limits:         limits,
	}
}

func claudeStatus(agent *claude.Claude) func(ctx context.Context) api.CLIStatus {
	return func(ctx context.Context) api.CLIStatus {
		limits := []api.CLILimit{}
		for _, window := range agent.RateWindows() {
			limits = append(limits, api.CLILimit{
				Kind:     window.Kind,
				Percent:  window.Utilization * 100,
				ResetsAt: unixTime(window.ResetsAt),
				Reached:  window.Rejected,
			})
		}
		return statusFrom(agent.Readiness(ctx), "", limits)
	}
}

func codexStatus(agent *codex.Codex) func(ctx context.Context) api.CLIStatus {
	return func(ctx context.Context) api.CLIStatus {
		status := agent.Status(ctx)
		limits := []api.CLILimit{}
		for _, window := range status.Limits {
			limits = append(limits, api.CLILimit{
				Kind:     window.Kind,
				Percent:  window.UsedPercent,
				ResetsAt: unixTime(window.ResetsAt),
				Reached:  window.UsedPercent >= 100,
			})
		}
		return statusFrom(status.Readiness, status.Plan, limits)
	}
}

func antigravityStatus(agent *antigravity.Antigravity) func(ctx context.Context) api.CLIStatus {
	return func(ctx context.Context) api.CLIStatus {
		status := agent.Status(ctx)
		limits := []api.CLILimit{}
		for _, limit := range status.Limits {
			limits = append(limits, api.CLILimit{
				Kind:     limit.Kind,
				Name:     limit.Name,
				Percent:  limit.UsedPercent,
				ResetsAt: limit.ResetsAt.UTC().Format(time.RFC3339),
				Reached:  limit.UsedPercent >= 100,
			})
		}
		return statusFrom(status.Readiness, status.Plan, limits)
	}
}

func unixTime(seconds int64) string {
	return time.Unix(seconds, 0).UTC().Format(time.RFC3339)
}
