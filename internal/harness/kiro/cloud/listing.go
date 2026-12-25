package cloud

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/irfnmzk/miko/internal/console"
)

const listTimeout = 40 * time.Second

type listedFolder struct {
	Sessions []struct {
		SessionID string `json:"sessionId"`
	} `json:"sessions"`
}

func (sandboxes *Sandboxes) exists(ctx context.Context, environment []string, sessionID string) (bool, error) {
	sandboxes.asking.Lock()
	defer sandboxes.asking.Unlock()
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, sandboxes.options.Command, "chat", "--list-sessions", "-f", "json")
	console.HideWindow(command)
	command.Dir = sandboxes.options.Directory
	command.Env = append(os.Environ(), environment...)
	output, err := command.Output()
	if err != nil {
		return false, fmt.Errorf("list kiro sandboxes: %w", err)
	}
	var folders []listedFolder
	if err := json.Unmarshal(output, &folders); err != nil {
		return false, fmt.Errorf("read kiro's sandboxes: %w", err)
	}
	for _, folder := range folders {
		for _, session := range folder.Sessions {
			if session.SessionID == sessionID {
				return true, nil
			}
		}
	}
	return false, nil
}
