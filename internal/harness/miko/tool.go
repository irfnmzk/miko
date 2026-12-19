package miko

import (
	"context"
	"encoding/json"
	"path"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	toolRead  = "read"
	toolBash  = "bash"
	toolEdit  = "edit"
	toolWrite = "write"
)

type toolOutcome struct {
	text   string
	images []harness.Image
	failed bool
	diffs  []harness.Diff
}

func failedOutcome(text string) toolOutcome {
	return toolOutcome{text: text, failed: true}
}

type workspace struct {
	machine    harness.Machine
	cwd        string
	steered    func() <-chan struct{}
	background func(line string, process harness.MachineProcess) (string, error)
	foreground time.Duration
}

func (place workspace) resolve(target string) string {
	if strings.HasPrefix(target, "~/") {
		target = path.Join(place.cwd, strings.TrimPrefix(target, "~/"))
	}
	if path.IsAbs(target) {
		return path.Clean(target)
	}
	return path.Join(place.cwd, target)
}

type builtInTool struct {
	declaration toolDeclaration
	snippet     string
	guidelines  []string
	kind        string
	run         func(ctx context.Context, place workspace, arguments json.RawMessage) toolOutcome
}

func builtInTools() []builtInTool {
	return []builtInTool{readTool(), bashTool(), editTool(), writeTool()}
}

func isBuiltInTool(name string) bool {
	switch name {
	case toolRead, toolBash, toolEdit, toolWrite:
		return true
	}
	return false
}

func declare(name string, description string, parameters string) toolDeclaration {
	return toolDeclaration{
		Type:     "function",
		Function: functionDeclaration{Name: name, Description: description, Parameters: json.RawMessage(parameters)},
	}
}
