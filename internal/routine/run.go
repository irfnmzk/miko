package routine

import (
	"context"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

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
	service.options.Store.FinishRun(ctx, run.ID, finished.Status, finished.Result, service.options.Now())
	if finished.Status == store.RunPosted {
		service.postToChat(ctx, routine, finished.Result)
	}
	if DecodeSchedule(routine.Schedule).Once != "" {
		service.options.Store.DeleteRoutine(ctx, routine.ID)
		service.publish(ctx, routine.BotID)
	}
}

func (service *Service) perform(ctx context.Context, routine store.Routine, run *store.RoutineRun) Outcome {
	bot, err := service.options.Store.Bot(ctx, routine.BotID)
	if err != nil {
		return Failed(fmt.Errorf("find bot: %w", err))
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return Failed(fmt.Errorf("find bot chat: %w", err))
	}
	runSession, err := service.options.Sessions.CreateRunSession(ctx, chat, "Routine: "+routine.Name)
	if err != nil {
		return Failed(fmt.Errorf("start run session: %w", err))
	}
	run.SessionID = runSession.ID
	if err := service.options.Store.CreateRun(ctx, *run); err != nil {
		return Failed(err)
	}
	prompt := service.runPrompt(ctx, routine, chat.ID, run.LateBy)
	return RunHiddenTurn(ctx, service.options.Sessions, runSession.ID, "routine "+routine.Name, prompt)
}

func (service *Service) postToChat(ctx context.Context, routine store.Routine, result string) {
	bot, err := service.options.Store.Bot(ctx, routine.BotID)
	if err != nil {
		return
	}
	service.options.Sessions.PostRoutineResult(ctx, bot.SessionID, routine.Name, result)
}
