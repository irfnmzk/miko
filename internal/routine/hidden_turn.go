package routine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	runTimeout       = 30 * time.Minute
	runPollInterval  = 250 * time.Millisecond
	stopWait         = 10 * time.Second
	QuietMarker      = "NO_UPDATE"
	quietReplyLength = 200
	noReplyResult    = "the run ended without a reply"
	timeoutResult    = "stopped after 30 minutes"
)

type Outcome struct {
	Status store.RunStatus
	Result string
}

func Failed(err error) Outcome {
	return Outcome{Status: store.RunFailed, Result: err.Error()}
}

func RunHiddenTurn(ctx context.Context, sessions *session.Service, sessionID string, trigger string, prompt string) Outcome {
	if err := sessions.StartHiddenTurn(ctx, sessionID, trigger, prompt); err != nil {
		return Failed(fmt.Errorf("start run: %w", err))
	}
	if !waitForTurn(ctx, sessions, sessionID) {
		return Outcome{Status: store.RunFailed, Result: timeoutResult}
	}
	items, err := sessions.Items(ctx, sessionID)
	if err != nil {
		return Failed(err)
	}
	return outcomeOf(items)
}

func waitForTurn(ctx context.Context, sessions *session.Service, sessionID string) bool {
	deadline := time.Now().Add(runTimeout)
	for sessions.IsRunning(sessionID) {
		if time.Now().After(deadline) {
			stopTurn(ctx, sessions, sessionID)
			return false
		}
		if pause(ctx, runPollInterval) != nil {
			return false
		}
	}
	return true
}

func stopTurn(ctx context.Context, sessions *session.Service, sessionID string) {
	sessions.Cancel(ctx, sessionID)
	stopDeadline := time.Now().Add(stopWait)
	for sessions.IsRunning(sessionID) && time.Now().Before(stopDeadline) {
		pause(ctx, runPollInterval/4)
	}
}

func pause(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func outcomeOf(items []api.Item) Outcome {
	errorText := ""
	for index := len(items) - 1; index >= 0; index-- {
		item := items[index]
		if item.Kind == api.ItemError && errorText == "" {
			errorText = item.Text
		}
		if item.Kind != api.ItemMessage || item.Role == "user" || strings.TrimSpace(item.Text) == "" {
			continue
		}
		if isQuiet(item.Text) {
			return Outcome{Status: store.RunQuiet}
		}
		return Outcome{Status: store.RunPosted, Result: strings.TrimSpace(item.Text)}
	}
	if errorText != "" {
		return Outcome{Status: store.RunFailed, Result: errorText}
	}
	return Failed(errors.New(noReplyResult))
}

func isQuiet(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.Contains(trimmed, QuietMarker) && len(trimmed) <= quietReplyLength
}
