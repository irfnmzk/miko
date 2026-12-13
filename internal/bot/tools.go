package bot

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
)

const (
	maxJobCharacters = 8000
	sourceBot        = "bot"
	sourceRestored   = "restored"
)

var setJobSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "job": {"type": "string", "description": "Your complete job, in plain words, as it should read from now on."}
  },
  "required": ["job"]
}`)

type toolbox struct {
	service *Service
	botID   string
}

func (service *Service) ResolveTools(token string) (mcp.Toolbox, bool) {
	botID, found := service.botForToken(token)
	if !found {
		return nil, false
	}
	return toolbox{service: service, botID: botID}, true
}

func (box toolbox) Tools() []mcp.Tool {
	return []mcp.Tool{{
		Name:        "set_job",
		Description: "Save your job: what the user wants you to do for them, in plain words. Call it when the user first tells you your job and whenever they change how you should work from now on. Pass the complete job each time. It takes effect immediately.",
		InputSchema: setJobSchema,
	}}
}

func (box toolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	if name != "set_job" {
		return "", mcp.ErrUnknownTool
	}
	var input struct {
		Job string `json:"job"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a job string")
	}
	if err := box.service.SetJob(ctx, box.botID, input.Job); err != nil {
		return "", err
	}
	return "Saved. This is your job from now on.", nil
}

func (service *Service) SetJob(ctx context.Context, botID string, job string) error {
	job = strings.TrimSpace(job)
	if job == "" {
		return errors.New("the job is empty")
	}
	if len(job) > maxJobCharacters {
		return errors.New("the job is too long; keep it under 8000 characters")
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	current, err := service.options.Store.CurrentJob(ctx, botID)
	if err != nil {
		return err
	}
	if current.Text == job {
		return nil
	}
	version, err := service.addJobVersion(ctx, record, job, sourceBot)
	if err != nil {
		return err
	}
	service.mutex.Lock()
	if _, known := service.injected[botID]; known {
		service.injected[botID] = version
	}
	service.mutex.Unlock()
	service.publish(ctx, record)
	return nil
}
