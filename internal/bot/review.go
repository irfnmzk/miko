package bot

import (
	"context"
	"log"
	"time"

	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	reviewEveryTurns   = 10
	reviewTimeout      = 15 * time.Minute
	reviewPollInterval = 500 * time.Millisecond
	reviewStopWait     = 10 * time.Second
)

func countsForReview(finished session.FinishedTurn) bool {
	if finished.Stopped || finished.Failed {
		return false
	}
	return finished.Trigger == session.TriggerUser || finished.Trigger == session.TriggerGroup
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	if finished.Session.BotID == "" {
		return
	}
	service.countForReview(ctx, finished)
	service.afterLetterTurn(ctx, finished)
}

func (service *Service) countForReview(ctx context.Context, finished session.FinishedTurn) {
	botID := finished.Session.BotID
	if !countsForReview(finished) {
		return
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil || record.SessionID != finished.Session.ID {
		return
	}
	pending, err := service.options.Store.CountReviewTurn(ctx, botID)
	if err == nil && pending >= reviewEveryTurns {
		service.StartReview(ctx, botID)
	}
}

func (service *Service) ChatIdle(ctx context.Context, record store.Session) {
	if record.BotID == "" {
		return
	}
	bot, err := service.options.Store.Bot(ctx, record.BotID)
	if err != nil || bot.SessionID != record.ID {
		return
	}
	review, err := service.options.Store.BotReview(ctx, record.BotID)
	if err == nil && review.PendingTurns > 0 {
		service.StartReview(ctx, record.BotID)
	}
}

func (service *Service) StartReview(ctx context.Context, botID string) bool {
	service.mutex.Lock()
	if service.reviewing[botID] {
		service.mutex.Unlock()
		return false
	}
	service.reviewing[botID] = true
	service.mutex.Unlock()
	go func() {
		defer service.finishReviewing(botID)
		if err := service.review(context.WithoutCancel(ctx), botID); err != nil {
			log.Printf("learning review for bot %s: %v", botID, err)
		}
	}()
	return true
}

func (service *Service) finishReviewing(botID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.reviewing, botID)
}

func (service *Service) review(ctx context.Context, botID string) error {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	state, err := service.options.Store.BotReview(ctx, botID)
	if err != nil {
		return err
	}
	items, err := service.options.Sessions.Items(ctx, bot.SessionID)
	if err != nil {
		return err
	}
	startedAt := service.options.Now()
	digest := reviewDigest(items, state.ReviewedUntil)
	if err := service.options.Store.MarkReviewed(ctx, botID, startedAt); err != nil {
		return err
	}
	if digest == "" {
		return nil
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return err
	}
	run, err := service.options.Sessions.CreateRunSession(ctx, chat, "Learning review")
	if err != nil {
		return err
	}
	if err := service.options.Sessions.StartHiddenTurn(ctx, run.ID, reviewTrigger, reviewPrompt(digest)); err != nil {
		return err
	}
	service.waitForReview(ctx, run.ID)
	return nil
}

func (service *Service) waitForReview(ctx context.Context, sessionID string) {
	deadline := time.Now().Add(reviewTimeout)
	for service.options.Sessions.IsRunning(sessionID) {
		if time.Now().After(deadline) {
			service.options.Sessions.Cancel(ctx, sessionID)
			stopDeadline := time.Now().Add(reviewStopWait)
			for service.options.Sessions.IsRunning(sessionID) && time.Now().Before(stopDeadline) {
				time.Sleep(reviewPollInterval)
			}
			return
		}
		time.Sleep(reviewPollInterval)
	}
}
