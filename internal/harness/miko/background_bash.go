package miko

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

func (agent *Agent) backgroundFor(ctx context.Context, sessionID string) func(line string, process harness.MachineProcess) (string, error) {
	if agent.options.Background == nil {
		return nil
	}
	return func(line string, process harness.MachineProcess) (string, error) {
		return agent.options.Background(ctx, sessionID, line, process)
	}
}

func (agent *Agent) foregroundLimit() time.Duration {
	if agent.options.Foreground > 0 {
		return agent.options.Foreground
	}
	return harness.ForegroundLimit
}
