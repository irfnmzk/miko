package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/background"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	defaultBackgroundLines = 40
	maxBackgroundLines     = 400
)

const runInBackgroundDescription = `Start a shell command in the background and get its job id.
- A command that finishes but may take over a minute (tests, builds, installs, long downloads, watching CI): end your turn after starting it, unless other work does not need its result. miko wakes you with the exit code and last lines when it ends.
- A server, or anything that keeps running: set ready_port or ready_text. The call returns when it is ready, or with its last lines when it failed or is not ready in time, and you go on in the same turn. It never ends, so nothing wakes you later.
- Start each server with its own call, and let it print instead of sending its output to a file, so ready_text and read_background can see it.
- Do not use nohup or & for this: miko cannot track, show or stop those.
Example: {"command": "cd worktrees/fix-login/web && npm run dev", "label": "Web app", "ready_port": 5173}
A command may run up to 4 hours; a miko restart stops it.`

var errBackgroundUnavailable = errors.New("background commands are not available in this workspace")

var runInBackgroundSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "command": {"type": "string", "description": "The shell command, run in your home folder like your other commands, such as cd repos/api && make test."},
    "label": {"type": "string", "description": "A short name the user will recognize, such as API tests."},
    "ready_port": {"type": "integer", "minimum": 1, "maximum": 65535, "description": "For a server: the port it listens on. The call returns once the port answers."},
    "ready_text": {"type": "string", "description": "For a server or a sign-in that waits: text it prints when it is ready, matched exactly, such as Local: or one-time code. With ready_port, both must be true."},
    "ready_seconds": {"type": "integer", "minimum": 1, "maximum": 60, "description": "How long to wait for ready; 30 when left out."}
  },
  "required": ["command"]
}`)

var readBackgroundSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "job": {"type": "string", "description": "The job id, such as job-3."},
    "lines": {"type": "number", "description": "How many of the last lines to show; 40 when left out."},
    "ready_port": {"type": "integer", "minimum": 1, "maximum": 65535, "description": "Wait until this port answers."},
    "ready_text": {"type": "string", "description": "Wait until the output holds this exact text."},
    "ready_seconds": {"type": "integer", "minimum": 1, "maximum": 60, "description": "How long to wait for ready; 30 when left out."}
  },
  "required": ["job"]
}`)

var killBackgroundSchema = json.RawMessage(`{
  "type": "object",
  "properties": {"job": {"type": "string", "description": "The job id, such as job-3."}},
  "required": ["job"]
}`)

func backgroundTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "run_in_background", Description: runInBackgroundDescription, InputSchema: runInBackgroundSchema},
		{Name: "list_background", Description: "List your background commands, running and recently ended, with their job ids.", InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`)},
		{Name: "read_background", Description: "Read the last lines of a background command's output, while it runs or after it ended. For a server that already runs, such as a command miko moved to the background, set ready_port or ready_text to wait until it is ready.", InputSchema: readBackgroundSchema},
		{Name: "kill_background", Description: "Stop a running background command and everything it started. You get no message for a command you stopped.", InputSchema: killBackgroundSchema},
	}
}

func (box toolbox) callBackgroundTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	commands := box.service.options.Background
	if commands == nil {
		return "", errBackgroundUnavailable
	}
	var input struct {
		Command string  `json:"command"`
		Label   string  `json:"label"`
		Job     string  `json:"job"`
		Lines   float64 `json:"lines"`
		readyInput
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	switch name {
	case "run_in_background":
		return box.runInBackground(ctx, input.Command, input.Label, input.readyInput)
	case "read_background":
		return box.readBackground(ctx, input.Job, backgroundLines(input.Lines), input.readyInput)
	case "kill_background":
		job, err := commands.Kill(box.botID, input.Job)
		if err != nil {
			return "", err
		}
		return background.Describe(job, box.service.options.Now()), nil
	}
	return box.listBackground(), nil
}

func (box toolbox) runInBackground(ctx context.Context, command string, label string, waitFor readyInput) (string, error) {
	ready, err := waitFor.ready()
	if err != nil {
		return "", err
	}
	sessionID, err := box.chatSession(ctx)
	if err != nil {
		return "", err
	}
	machine, err := box.service.sessionMachine(ctx, sessionID)
	if err != nil {
		return "", err
	}
	request := background.StartRequest{
		BotID:     box.botID,
		SessionID: sessionID,
		Label:     label,
		Machine:   machine,
		Command:   harness.MachineCommand{Line: command, Directory: box.service.workingHome(box.botID)},
	}
	if waitFor.wanted() {
		return box.startAndAwaitReady(ctx, request, ready)
	}
	job, err := box.service.options.Background.Start(ctx, request)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(backgroundStarted, job.ID, job.Label), nil
}

func (box toolbox) chatSession(ctx context.Context) (string, error) {
	record, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", err
	}
	return box.service.botSession(ctx, record), nil
}

func (service *Service) sessionMachine(ctx context.Context, sessionID string) (harness.Machine, error) {
	if service.options.Machines == nil {
		return nil, errors.New("you have no computer")
	}
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return service.options.Machines(ctx, record.HarnessSessionID)
}

func (box toolbox) listBackground() string {
	jobs := box.service.options.Background.List(box.botID)
	if len(jobs) == 0 {
		return "You have no background commands."
	}
	lines := make([]string, 0, len(jobs))
	for _, job := range jobs {
		lines = append(lines, "- "+background.Describe(job, box.service.options.Now()))
	}
	return strings.Join(lines, "\n")
}

func backgroundLines(requested float64) int {
	if requested <= 0 {
		return defaultBackgroundLines
	}
	return min(int(requested), maxBackgroundLines)
}

func backgroundOutputText(job background.Job, output string, now time.Time) string {
	if strings.TrimSpace(output) == "" {
		output = "(no output yet)"
	}
	return background.Describe(job, now) + "\n```\n" + output + "\n```"
}

func (service *Service) StopBackground(sessionID string, jobID string) error {
	if service.options.Background == nil {
		return errBackgroundUnavailable
	}
	_, err := service.options.Background.StopForUser(sessionID, jobID)
	if errors.Is(err, background.ErrUnknownJob) {
		return store.ErrNotFound
	}
	return err
}
