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
	backgroundStarted = "Started %s (%s). You get a message only when it ends. If it finishes on its own, end your turn now unless other work does not need its result. If it is a server or watcher, do not end your turn to wait for it: check that it is ready, then go on with the work."
	backgroundReady   = "Started %s (%s) and it is ready. It keeps running; go on with the work now."
	backgroundEnded   = "%s (%s) ended before it was ready, with exit code %d. Read its last lines, fix the cause and start it again."
	backgroundStopped = "The user stopped %s (%s) before it was ready. Do not start it again unless the user asks."
	backgroundLate    = "Started %s (%s), but it is not ready after %s. It still runs. Read its last lines: when it is still starting, check again with read_background; when it is stuck, stop it with kill_background and fix the cause. Do not end your turn to wait for it."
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

func readyText(result background.StartResult, waited time.Duration) string {
	job := result.Job
	text := fmt.Sprintf(backgroundReady, job.ID, job.Label)
	switch {
	case job.Killed:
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
