package machinetools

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

func writeTool() Tool {
	return Tool{
		Name:        Write,
		Description: writeDescription,
		Parameters:  json.RawMessage(writeParameters),
		Snippet:     "Create or overwrite files",
		Guidelines:  []string{"Use write only for new files or complete rewrites."},
		Kind:        "edit",
		Run:         runWrite,
	}
}

func runWrite(ctx context.Context, place Place, raw json.RawMessage) Outcome {
	var arguments writeArguments
	if problem := decodeArguments(Write, raw, &arguments, "path", "content"); problem != "" {
		return Failed(problem)
	}
	target := place.Resolve(arguments.Path)
	previous, _ := place.Machine.ReadFile(ctx, target)
	if err := place.Machine.WriteFile(ctx, target, strings.NewReader(arguments.Content)); err != nil {
		return Failed(err.Error())
	}
	return Outcome{
		Text:  "Successfully wrote to " + arguments.Path,
		Diffs: []harness.Diff{{Path: target, OldText: string(previous), NewText: arguments.Content}},
	}
}
