package thread

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const maxSummaryCharacters = 4000

var (
	ErrNotAThread       = errors.New("ready_for_review only works inside a thread")
	ErrAlreadyFinished  = problem.New("This thread is already finished.")
	errNeedsSummary     = errors.New("give a short summary: what you did and what is left")
	errSummaryTooLong   = errors.New("keep the summary under 4000 characters")
	errCleanUnfinished  = errors.New("only finished threads can be cleaned up; the user finishes threads")
	errAlreadyCleanedUp = errors.New("that thread is already cleaned up")
)

func (service *Service) MarkReady(ctx context.Context, sessionID string, summary string) (store.Thread, error) {
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		return store.Thread{}, ErrNotAThread
	}
	summary = strings.TrimSpace(summary)
	if summary == "" {
		return store.Thread{}, errNeedsSummary
	}
	if len([]rune(summary)) > maxSummaryCharacters {
		return store.Thread{}, errSummaryTooLong
	}
	thread.State = store.ThreadReady
	thread.Summary = summary
	thread.ReadyAt = service.options.Now()
	if err := service.save(ctx, thread); err != nil {
		return store.Thread{}, err
	}
	service.postToMainChat(ctx, thread, api.ThreadEventReady)
	return thread, nil
}

func (service *Service) Finish(ctx context.Context, threadID string) error {
	thread, err := service.options.Store.Thread(ctx, threadID)
	if err != nil {
		return err
	}
	return service.finish(ctx, thread, api.ThreadEventFinished)
}

func (service *Service) finish(ctx context.Context, thread store.Thread, event api.ThreadEvent) error {
	if !isActive(thread.State) {
		return ErrAlreadyFinished
	}
	service.options.Sessions.Cancel(ctx, thread.SessionID)
	thread.State = store.ThreadFinished
	thread.FinishedAt = service.options.Now()
	if err := service.save(ctx, thread); err != nil {
		return err
	}
	service.postToMainChat(ctx, thread, event)
	return nil
}

func (service *Service) Stop(ctx context.Context, threadID string) error {
	thread, err := service.options.Store.Thread(ctx, threadID)
	if err != nil {
		return err
	}
	return service.options.Sessions.Cancel(ctx, thread.SessionID)
}

func (service *Service) StopOfBot(ctx context.Context, botID string, threadID string) error {
	thread, err := service.ofBot(ctx, botID, threadID)
	if err != nil {
		return err
	}
	return service.options.Sessions.Cancel(ctx, thread.SessionID)
}

func (service *Service) TurnStarted(ctx context.Context, sessionID string) {
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		return
	}
	service.mutex.Lock()
	service.turnStarts[sessionID] = service.options.Now()
	service.mutex.Unlock()
	untitled := thread.Title == UntitledThread
	service.nameFromFirstMessage(ctx, &thread)
	if thread.State == store.ThreadOpen && !untitled {
		service.Publish(ctx, thread.BotID)
		return
	}
	thread.State = store.ThreadOpen
	thread.FinishedAt = time.Time{}
	thread.NudgedAt = time.Time{}
	service.save(ctx, thread)
}

func (service *Service) TurnEnded(ctx context.Context, sessionID string) {
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		return
	}
	service.mutex.Lock()
	delete(service.turnStarts, sessionID)
	service.mutex.Unlock()
	service.Publish(ctx, thread.BotID)
}

func (service *Service) CleanUp(ctx context.Context, botID string, threadID string) error {
	thread, err := service.ofBot(ctx, botID, threadID)
	if err != nil {
		return err
	}
	if thread.State == store.ThreadCleaned {
		return errAlreadyCleanedUp
	}
	if thread.State != store.ThreadFinished {
		return errCleanUnfinished
	}
	if _, err := service.options.RunInHome(ctx, botID, "rm -rf -- '"+service.Folder(botID, thread.ID)+"'"); err != nil {
		return err
	}
	thread.State = store.ThreadCleaned
	thread.ReportedState = store.ThreadCleaned
	return service.save(ctx, thread)
}

func (service *Service) postToMainChat(ctx context.Context, thread store.Thread, event api.ThreadEvent) {
	bot, err := service.options.Store.Bot(ctx, thread.BotID)
	if err != nil {
		return
	}
	mention := api.ThreadMention{ID: thread.ID, BotID: thread.BotID, Title: thread.Title, Event: event}
	service.options.Sessions.PostThreadUpdate(ctx, bot.SessionID, mention)
}
