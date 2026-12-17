package miko

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const writeDescription = "Write content to a file. Creates the file if it doesn't exist, overwrites if it does. Automatically creates parent directories."

const writeParameters = `{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "Path to the file to write (relative or absolute)"},
    "content": {"type": "string", "description": "Content to write to the file"}
  },
  "required": ["path", "content"]
}`

type writeArguments struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func writeTool() builtInTool {
	return builtInTool{
		declaration: declare(toolWrite, writeDescription, writeParameters),
		snippet:     "Create or overwrite files",
		guidelines:  []string{"Use write only for new files or complete rewrites."},
		kind:        "edit",
		run:         runWrite,
	}
}

func runWrite(ctx context.Context, place workspace, raw json.RawMessage) toolOutcome {
	var arguments writeArguments
	if problem := decodeArguments(toolWrite, raw, &arguments, "path", "content"); problem != "" {
		return failedOutcome(problem)
	}
	target := place.resolve(arguments.Path)
	previous, _ := place.machine.ReadFile(ctx, target)
	if err := place.machine.WriteFile(ctx, target, strings.NewReader(arguments.Content)); err != nil {
		return failedOutcome(err.Error())
	}
	return toolOutcome{
		text:  "Successfully wrote to " + arguments.Path,
		diffs: []harness.Diff{{Path: target, OldText: string(previous), NewText: arguments.Content}},
	}
}
