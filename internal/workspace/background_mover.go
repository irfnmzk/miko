package workspace

import (
	"context"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/background"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

func backgroundMover(database *store.Store, commands *background.Service) harness.Backgrounder {
	return func(ctx context.Context, agentSessionID string, line string, process harness.MachineProcess) (string, error) {
		record, err := database.SessionByHarnessSessionID(ctx, agentSessionID)
		if err != nil {
			return "", fmt.Errorf("find the chat of agent session %s: %w", agentSessionID, err)
		}
		if record.BotID == "" {
			return "", fmt.Errorf("chat %s has no bot", record.ID)
		}
		job := commands.Adopt(record.BotID, record.ID, "", line, process)
		return job.ID, nil
	}
}

func runningCommands(commands *background.Service) func(sessionID string) []api.BackgroundCommand {
	return func(sessionID string) []api.BackgroundCommand {
		running := []api.BackgroundCommand{}
		for _, job := range commands.RunningIn(sessionID) {
			running = append(running, api.BackgroundCommand{ID: job.ID, Label: job.Label, Line: job.Line, StartedAt: job.StartedAt.UTC().Format(time.RFC3339Nano)})
		}
		return running
	}
}
