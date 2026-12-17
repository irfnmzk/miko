package thread

import (
	"context"
	"errors"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const maxSummaryCharacters = 4000

var (
	ErrNotAThread       = errors.New("this tool only works inside a thread")
	ErrAlreadyFinished  = problem.New("This task is already finished.")
	errCleanUnfinished  = errors.New("only a thread whose task is done or dropped can be cleaned up")
	errAlreadyCleanedUp = errors.New("that thread is already cleaned up")
)

func (service *Service) Finish(ctx context.Context, taskID string) error {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return err
	}
	return service.close(ctx, task, store.TaskDone, api.ThreadEventFinished)
}

func (service *Service) Reopen(ctx context.Context, taskID string) error {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return err
	}
	if !task.Status.Closed() {
		return nil
	}
	reopened := store.TaskTodo
	if _, err := service.options.Store.ThreadOfTask(ctx, task.ID); err == nil {
		reopened = store.TaskWorking
	}
	if err := service.setStatus(ctx, &task, reopened); err != nil {
		return err
	}
	service.Publish(ctx, task.BotID)
	return nil
}

func (service *Service) close(ctx context.Context, task store.BotTask, status store.TaskStatus, event api.ThreadEvent) error {
	if task.Status.Closed() {
		return ErrAlreadyFinished
	}
	if err := service.setStatus(ctx, &task, status); err != nil {
		return err
	}
	service.TaskClosed(ctx, task, event)
	return nil
}

func (service *Service) TaskClosed(ctx context.Context, task store.BotTask, event api.ThreadEvent) {
	thread, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	if err == nil {
		service.options.Sessions.Cancel(ctx, thread.SessionID)
		service.postToMainChat(ctx, thread, event)
	}
	service.Publish(ctx, task.BotID)
}

func (service *Service) Stop(ctx context.Context, taskID string) error {
	thread, err := service.options.Store.ThreadOfTask(ctx, taskID)
	if err != nil {
		return err
	}
	return service.options.Sessions.Cancel(ctx, thread.SessionID)
}

func (service *Service) StopOfBot(ctx context.Context, botID string, taskID string) error {
	_, thread, err := service.threadOfTask(ctx, botID, taskID)
	if err != nil {
		return err
	}
	return service.options.Sessions.Cancel(ctx, thread.SessionID)
}

func (service *Service) TurnStarted(ctx context.Context, sessionID string) {
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		service.publishBotOfSession(ctx, sessionID)
		return
	}
	service.mutex.Lock()
	service.turnStarts[sessionID] = service.options.Now()
	service.mutex.Unlock()
	service.nameFromFirstMessage(ctx, &thread)
	service.reopen(ctx, thread)
	service.Publish(ctx, thread.BotID)
}

func (service *Service) reopen(ctx context.Context, thread store.Thread) {
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil || task.Status == store.TaskWorking {
		return
	}
	service.setStatus(ctx, &task, store.TaskWorking)
	thread.NudgedAt = time.Time{}
	service.save(ctx, thread)
}

func (service *Service) TurnEnded(ctx context.Context, sessionID string) {
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		service.publishBotOfSession(ctx, sessionID)
		return
	}
	service.mutex.Lock()
	delete(service.turnStarts, sessionID)
	service.mutex.Unlock()
	service.Publish(ctx, thread.BotID)
}

func (service *Service) publishBotOfSession(ctx context.Context, sessionID string) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || record.BotID == "" {
		return
	}
	service.Publish(ctx, record.BotID)
}

func (service *Service) CleanUp(ctx context.Context, botID string, taskID string) error {
	task, thread, err := service.threadOfTask(ctx, botID, taskID)
	if err != nil {
		return err
	}
	if thread.Cleaned() {
		return errAlreadyCleanedUp
	}
	if !task.Status.Closed() {
		return errCleanUnfinished
	}
	if _, err := service.options.RunInHome(ctx, botID, cleanUpLine(service.Folder(botID, thread.ID))); err != nil {
		return err
	}
	thread.CleanedAt = service.options.Now()
	if err := service.save(ctx, thread); err != nil {
		return err
	}
	service.Publish(ctx, botID)
	return nil
}

func (service *Service) postToMainChat(ctx context.Context, thread store.Thread, event api.ThreadEvent) {
	bot, err := service.options.Store.Bot(ctx, thread.BotID)
	if err != nil {
		return
	}
	mention := api.ThreadMention{ID: thread.ID, BotID: thread.BotID, Title: thread.Title, Event: event}
	service.options.Sessions.PostThreadUpdate(ctx, bot.SessionID, mention)
}
