package workspace

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/claude"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
	"github.com/irfnmzk/miko/internal/mcp"
)

func (workspace *Workspace) startClaude(home string, listener harness.Listener, servedTools *machinetools.Served) (*claude.Claude, error) {
	logs, err := os.OpenFile(filepath.Join(home, "claude.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open claude log: %w", err)
	}
	workspace.onRelease(func() { logs.Close() })
	return claude.New(claude.Options{
		Home:             filepath.Join(home, "claude"),
		Logs:             logs,
		Listener:         listener,
		ToolServer:       servedTools.ToolServer,
		ForgetToolServer: servedTools.Forget,
	}), nil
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

func claudeStatus(agent *claude.Claude) func(ctx context.Context) api.ClaudeStatus {
	return func(ctx context.Context) api.ClaudeStatus {
		readiness := agent.Readiness(ctx)
		status := api.ClaudeStatus{
			Installed:      readiness.Installed,
			SignedIn:       readiness.SignedIn,
			Account:        readiness.Account,
			InstallCommand: readiness.InstallCommand,
			SignInCommand:  readiness.SignInCommand,
			Limits:         []api.ClaudeLimit{},
		}
		for _, window := range agent.RateWindows() {
			status.Limits = append(status.Limits, api.ClaudeLimit{
				Kind:     window.Kind,
				Percent:  window.Utilization * 100,
				ResetsAt: time.Unix(window.ResetsAt, 0).UTC().Format(time.RFC3339),
				Reached:  window.Rejected,
			})
		}
		sort.Slice(status.Limits, func(left, right int) bool { return status.Limits[left].Kind < status.Limits[right].Kind })
		return status
	}
}
