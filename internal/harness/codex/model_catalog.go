package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/console"
)

const catalogFileName = "model-catalog.json"

var catalogFieldsWithoutBuiltInTools = map[string]any{
	"apply_patch_tool_type":        nil,
	"tool_mode":                    nil,
	"multi_agent_version":          nil,
	"experimental_supported_tools": []any{},
	"supports_search_tool":         false,
}

func (codex *Codex) writeModelCatalog(ctx context.Context, command string) (string, error) {
	listCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	run := exec.CommandContext(listCtx, command, "debug", "models")
	run.Env = codex.environment()
	console.HideWindow(run)
	output, err := run.Output()
	if err != nil {
		return "", fmt.Errorf("read codex's model catalog: %w", err)
	}
	patched, err := withoutBuiltInTools(output)
	if err != nil {
		return "", err
	}
	path := filepath.Join(codex.options.Home, catalogFileName)
	if err := os.WriteFile(path, patched, 0o600); err != nil {
		return "", fmt.Errorf("write codex's model catalog: %w", err)
	}
	return path, nil
}

func withoutBuiltInTools(raw []byte) ([]byte, error) {
	var catalog map[string]any
	if err := json.Unmarshal(raw, &catalog); err != nil {
		return nil, fmt.Errorf("decode codex's model catalog: %w", err)
	}
	models, isList := catalog["models"].([]any)
	if !isList || len(models) == 0 {
		return nil, fmt.Errorf("codex's model catalog lists no models")
	}
	for _, entry := range models {
		model, isObject := entry.(map[string]any)
		if !isObject {
			continue
		}
		for field, value := range catalogFieldsWithoutBuiltInTools {
			model[field] = value
		}
	}
	encoded, err := json.Marshal(catalog)
	if err != nil {
		return nil, fmt.Errorf("encode codex's model catalog: %w", err)
	}
	return encoded, nil
}
