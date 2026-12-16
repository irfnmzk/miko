package watcher

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) wake(ctx context.Context, watcher store.Watcher, events Events) {
	run := store.WatcherRun{
		ID:          newID(),
		WatcherID:   watcher.ID,
		BotID:       watcher.BotID,
		WatcherName: watcher.Name,
		Events:      events.Count(),
		Status:      store.RunRunning,
		StartedAt:   service.options.Now(),
	}
	finished := service.perform(ctx, watcher, events, &run)
	service.options.Store.FinishWatcherRun(ctx, run.ID, finished.Status, finished.Result, service.options.Now())
	if finished.Status == store.RunPosted {
		service.postToChat(ctx, watcher, finished.Result)
	}
}

func (service *Service) perform(ctx context.Context, watcher store.Watcher, events Events, run *store.WatcherRun) routine.Outcome {
	bot, err := service.options.Store.Bot(ctx, watcher.BotID)
	if err != nil {
		return routine.Failed(fmt.Errorf("find bot: %w", err))
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return routine.Failed(fmt.Errorf("find bot chat: %w", err))
	}
	runSession, err := service.options.Sessions.CreateRunSession(ctx, chat, "Watcher: "+watcher.Name)
	if err != nil {
		return routine.Failed(fmt.Errorf("start run session: %w", err))
	}
	run.SessionID = runSession.ID
	if err := service.options.Store.CreateWatcherRun(ctx, *run); err != nil {
		return routine.Failed(err)
	}
	prompt := service.wakePrompt(ctx, watcher, events, chat.ID)
	return routine.RunHiddenTurn(ctx, service.options.Sessions, runSession.ID, "watcher "+watcher.Name, prompt)
}

func (service *Service) postToChat(ctx context.Context, watcher store.Watcher, text string) {
	bot, err := service.options.Store.Bot(ctx, watcher.BotID)
	if err != nil {
		return
	}
	service.options.Sessions.PostWatcherResult(ctx, bot.SessionID, watcher.Name, text)
}
