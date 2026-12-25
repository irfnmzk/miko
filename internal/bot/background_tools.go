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

var errBackgroundUnavailable = errors.New("background commands are not available in this workspace")

var runInBackgroundSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "command": {"type": "string", "description": "The shell command, run in your home folder like your other commands, such as cd repos/api && make test."},
    "label": {"type": "string", "description": "A short name the user will recognize, such as API tests."}
  },
  "required": ["command"]
}`)

var readBackgroundSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "job": {"type": "string", "description": "The job id, such as job-3."},
    "lines": {"type": "number", "description": "How many of the last lines to show; 40 when left out."}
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
		{Name: "run_in_background", Description: "Run a shell command on your computer in the background and get its job id at once. Use it for anything that may take more than a minute: tests, builds, installs, long downloads, and for servers. miko sends you a message with the exit code and last lines only when it ends, so for a command that finishes, end your turn instead of waiting or checking in a loop. A server or watcher does not end and sends no message while it runs: in the same turn, check that it is ready and go on with the work. It may run up to 4 hours; a miko restart stops it.", InputSchema: runInBackgroundSchema},
		{Name: "list_background", Description: "List your background commands, running and recently ended, with their job ids.", InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`)},
		{Name: "read_background", Description: "Read the last lines of a background command's output, while it runs or after it ended.", InputSchema: readBackgroundSchema},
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
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	switch name {
	case "run_in_background":
		return box.runInBackground(ctx, input.Command, input.Label)
	case "read_background":
		job, output, err := commands.Output(box.botID, input.Job, backgroundLines(input.Lines))
		if err != nil {
			return "", err
		}
		return backgroundOutputText(job, output, box.service.options.Now()), nil
	case "kill_background":
		job, err := commands.Kill(box.botID, input.Job)
		if err != nil {
			return "", err
		}
		return background.Describe(job, box.service.options.Now()), nil
	}
	return box.listBackground(), nil
}

func (box toolbox) runInBackground(ctx context.Context, command string, label string) (string, error) {
	sessionID, err := box.chatSession(ctx)
	if err != nil {
		return "", err
	}
	machine, err := box.service.sessionMachine(ctx, sessionID)
	if err != nil {
		return "", err
	}
	job, err := box.service.options.Background.Start(ctx, background.StartRequest{
		BotID:     box.botID,
		SessionID: sessionID,
		Label:     label,
		Machine:   machine,
		Command:   harness.MachineCommand{Line: command, Directory: box.service.workingHome(box.botID)},
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Started %s (%s). You get a message only when it ends. If it finishes on its own, end your turn now unless other work does not need its result. If it is a server or watcher, do not end your turn to wait for it: check that it is ready, then go on with the work.", job.ID, job.Label), nil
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
