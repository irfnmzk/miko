package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/irfnmzk/miko/internal/console"
)

var allowedBuiltInTools = map[string]bool{"message_user": true}

type promptItem struct {
	Type  string        `json:"type"`
	Tools []offeredTool `json:"tools"`
}

type offeredTool struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (codex *Codex) checkBuiltInTools(ctx context.Context, command string, catalogPath string) error {
	checkCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	arguments := append([]string{"debug", "prompt-input"}, lockedDownFlags(catalogPath)...)
	run := exec.CommandContext(checkCtx, command, append(arguments, "hi")...)
	run.Env = codex.environment()
	run.Dir = codex.options.Home
	console.HideWindow(run)
	output, err := run.Output()
	if err != nil {
		return fmt.Errorf("check codex's tools: %w", err)
	}
	extra, err := unexpectedTools(output)
	if err != nil {
		return err
	}
	if len(extra) > 0 {
		return fmt.Errorf("this Codex gives the model its own tools (%s), which would run outside the bot's computer; update miko", strings.Join(extra, ", "))
	}
	return nil
}

func unexpectedTools(raw []byte) ([]string, error) {
	var items []promptItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("read codex's tools: %w", err)
	}
	extra := []string{}
	for _, item := range items {
		if item.Type != "additional_tools" {
			continue
		}
		for _, tool := range item.Tools {
			if !allowedBuiltInTools[tool.Name] {
				extra = append(extra, tool.Name)
			}
		}
	}
	sort.Strings(extra)
	return extra, nil
}
