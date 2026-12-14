package routine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	runTimeout       = 30 * time.Minute
	runPollInterval  = 250 * time.Millisecond
	stopWait         = 10 * time.Second
	quietMarker      = "NO_UPDATE"
	quietReplyLength = 200
	noReplyResult    = "the run ended without a reply"
	timeoutResult    = "stopped after 30 minutes"
)

type outcome struct {
	status store.RunStatus
	result string
}

func (service *Service) execute(ctx context.Context, routine store.Routine, lateBy time.Duration) {
	run := store.RoutineRun{
		ID:          newID(),
		RoutineID:   routine.ID,
		BotID:       routine.BotID,
		RoutineName: routine.Name,
		Status:      store.RunRunning,
		LateBy:      lateBy,
		StartedAt:   service.options.Now(),
	}
	finished := service.perform(ctx, routine, &run)
	service.options.Store.FinishRun(ctx, run.ID, finished.status, finished.result, service.options.Now())
	if finished.status == store.RunPosted {
		service.postToChat(ctx, routine, finished.result)
	}
	if DecodeSchedule(routine.Schedule).Once != "" {
		service.options.Store.DeleteRoutine(ctx, routine.ID)
		service.publish(ctx, routine.BotID)
	}
}

func (service *Service) perform(ctx context.Context, routine store.Routine, run *store.RoutineRun) outcome {
	bot, err := service.options.Store.Bot(ctx, routine.BotID)
	if err != nil {
		return failed(fmt.Errorf("find bot: %w", err))
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return failed(fmt.Errorf("find bot chat: %w", err))
	}
	runSession, err := service.options.Sessions.CreateRunSession(ctx, chat, "Routine: "+routine.Name)
	if err != nil {
		return failed(fmt.Errorf("start run session: %w", err))
	}
	run.SessionID = runSession.ID
	if err := service.options.Store.CreateRun(ctx, *run); err != nil {
		return failed(err)
	}
	prompt := service.runPrompt(ctx, routine, chat.ID, run.LateBy)
	if err := service.options.Sessions.StartHiddenTurn(ctx, runSession.ID, "routine "+routine.Name, prompt); err != nil {
		return failed(fmt.Errorf("start run: %w", err))
	}
	if !service.waitForTurn(ctx, runSession.ID) {
		return outcome{status: store.RunFailed, result: timeoutResult}
	}
	return service.collect(ctx, runSession.ID)
}

func failed(err error) outcome {
	return outcome{status: store.RunFailed, result: err.Error()}
}

func (service *Service) waitForTurn(ctx context.Context, sessionID string) bool {
	deadline := time.Now().Add(runTimeout)
	for service.options.Sessions.IsRunning(sessionID) {
		if time.Now().After(deadline) {
			service.stopTurn(ctx, sessionID)
			return false
		}
		if pause(ctx, runPollInterval) != nil {
			return false
		}
	}
	return true
}

func (service *Service) stopTurn(ctx context.Context, sessionID string) {
	service.options.Sessions.Cancel(ctx, sessionID)
	stopDeadline := time.Now().Add(stopWait)
	for service.options.Sessions.IsRunning(sessionID) && time.Now().Before(stopDeadline) {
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

func (service *Service) collect(ctx context.Context, sessionID string) outcome {
	items, err := service.options.Sessions.Items(ctx, sessionID)
	if err != nil {
		return failed(err)
	}
	return outcomeOf(items)
}

func outcomeOf(items []api.Item) outcome {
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
			return outcome{status: store.RunQuiet}
		}
		return outcome{status: store.RunPosted, result: strings.TrimSpace(item.Text)}
	}
	if errorText != "" {
		return outcome{status: store.RunFailed, result: errorText}
	}
	return failed(errors.New(noReplyResult))
}

func isQuiet(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.Contains(trimmed, quietMarker) && len(trimmed) <= quietReplyLength
}

func (service *Service) postToChat(ctx context.Context, routine store.Routine, result string) {
	bot, err := service.options.Store.Bot(ctx, routine.BotID)
	if err != nil {
		return
	}
	service.options.Sessions.PostRoutineResult(ctx, bot.SessionID, routine.Name, result)
}
