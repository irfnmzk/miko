package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/background"
)

const (
	backgroundStarted = "Started %s (%s). You get a message only when it ends. If it finishes on its own, end your turn now unless other work does not need its result. If it is a server or watcher, do not end your turn to wait for it: call read_background with ready_port or ready_text, then go on with the work."
	backgroundReady   = "%s (%s) is ready. It keeps running; go on with the work now."
	backgroundEnded   = "%s (%s) is not running: it ended with exit code %d. Read its last lines; when it is a server, fix the cause and start it again."
	backgroundStopped = "The user stopped %s (%s). Do not start it again unless the user asks."
	backgroundLate    = "%s (%s) is not ready after %s. It still runs. Read its last lines: when it is still starting, call read_background again with the same ready_port or ready_text; when it is stuck, stop it with kill_background and fix the cause. Do not end your turn to wait for it."
)

type readyInput struct {
	Port    int     `json:"ready_port"`
	Text    string  `json:"ready_text"`
	Seconds float64 `json:"ready_seconds"`
}

func (input readyInput) wanted() bool {
	return input.Port != 0 || input.Text != ""
}

func (input readyInput) ready() (background.Ready, error) {
	if input.Port < 0 || input.Port > 65535 {
		return background.Ready{}, errors.New("ready_port must be a port from 1 to 65535")
	}
	if !input.wanted() && input.Seconds != 0 {
		return background.Ready{}, errors.New("ready_seconds needs ready_port or ready_text")
	}
	return background.Ready{Port: input.Port, Text: input.Text, Within: readyWait(input.Seconds)}, nil
}

func readyWait(seconds float64) time.Duration {
	if seconds <= 0 {
		return background.DefaultReadyWait
	}
	return time.Duration(min(seconds, background.MaxReadyWait.Seconds()) * float64(time.Second))
}

func (box toolbox) startAndAwaitReady(ctx context.Context, request background.StartRequest, ready background.Ready) (string, error) {
	result, err := box.service.options.Background.StartAndAwaitReady(ctx, request, ready)
	if err != nil {
		return "", err
	}
	return readyText(result, ready.Within), nil
}

func (box toolbox) readBackground(ctx context.Context, jobID string, lines int, waitFor readyInput) (string, error) {
	commands := box.service.options.Background
	ready, err := waitFor.ready()
	if err != nil {
		return "", err
	}
	if !waitFor.wanted() {
		job, output, err := commands.Output(box.botID, jobID, lines)
		if err != nil {
			return "", err
		}
		return backgroundOutputText(job, output, box.service.options.Now()), nil
	}
	sessionID, err := box.chatSession(ctx)
	if err != nil {
		return "", err
	}
	machine, err := box.service.sessionMachine(ctx, sessionID)
	if err != nil {
		return "", err
	}
	result, err := commands.AwaitReady(ctx, background.AwaitRequest{BotID: box.botID, SessionID: sessionID, JobID: jobID, Lines: lines, Machine: machine, Ready: ready})
	if err != nil {
		return "", err
	}
	return readyText(result, ready.Within), nil
}

func readyText(result background.ReadyResult, waited time.Duration) string {
	job := result.Job
	text := fmt.Sprintf(backgroundReady, job.ID, job.Label)
	switch {
	case job.StoppedByUser():
		text = fmt.Sprintf(backgroundStopped, job.ID, job.Label)
	case result.State == background.ReadyEnded:
		text = fmt.Sprintf(backgroundEnded, job.ID, job.Label, job.ExitCode)
	case result.State == background.ReadyLate:
		text = fmt.Sprintf(backgroundLate, job.ID, job.Label, background.Duration(waited))
	}
	output := result.Output
	if strings.TrimSpace(output) == "" {
		output = "(no output yet)"
	}
	return text + "\n```\n" + output + "\n```"
}
