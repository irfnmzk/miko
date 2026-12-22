package machinetools

import (
	"context"
	"encoding/json"
	"path"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	Read  = "read"
	Bash  = "bash"
	Edit  = "edit"
	Write = "write"
)

type Outcome struct {
	Text   string
	Images []harness.Image
	Failed bool
	Diffs  []harness.Diff
}

func Failed(text string) Outcome {
	return Outcome{Text: text, Failed: true}
}

type Place struct {
	Machine    harness.Machine
	Cwd        string
	Steered    func() <-chan struct{}
	Background func(line string, process harness.MachineProcess) (string, error)
	Foreground time.Duration
}

func (place Place) Resolve(target string) string {
	if strings.HasPrefix(target, "~/") {
		target = path.Join(place.Cwd, strings.TrimPrefix(target, "~/"))
	}
	if path.IsAbs(target) {
		return path.Clean(target)
	}
	return path.Join(place.Cwd, target)
}

func (place Place) slowSignal() <-chan time.Time {
	if place.Background == nil || place.Foreground <= 0 {
		return nil
	}
	return time.After(place.Foreground)
}

func (place Place) steeredSignal() <-chan struct{} {
	if place.Steered == nil || place.Background == nil {
		return nil
	}
	return place.Steered()
}

type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
	Snippet     string
	Guidelines  []string
	Kind        string
	Run         func(ctx context.Context, place Place, arguments json.RawMessage) Outcome
}

func All() []Tool {
	return []Tool{readTool(), bashTool(), editTool(), writeTool()}
}

func Find(name string) (Tool, bool) {
	for _, tool := range All() {
		if tool.Name == name {
			return tool, true
		}
	}
	return Tool{}, false
}

func IsBuiltIn(name string) bool {
	_, found := Find(name)
	return found
}
