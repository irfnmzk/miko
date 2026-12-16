package thread

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerStarted       = "your main chat started this thread"
	UntitledThread       = "New thread"
	maxTitleCharacters   = 80
	maxRequestCharacters = 8000
)

type StartRequest struct {
	BotID     string
	Title     string
	Text      string
	StartedBy string
}

func (service *Service) Start(ctx context.Context, request StartRequest) (store.Thread, error) {
	title, text, err := checkStart(request.Title, request.Text)
	if err != nil {
		return store.Thread{}, err
	}
	if err := service.checkRoom(ctx, request.BotID); err != nil {
		return store.Thread{}, err
	}
	thread, err := service.create(ctx, request.BotID, title, request.StartedBy, store.ThreadOpen)
	if err != nil {
		return store.Thread{}, err
	}
	mention := api.ThreadMention{ID: thread.ID, BotID: thread.BotID, Title: thread.Title, Event: api.ThreadEventRequest}
	service.options.Sessions.PostThreadRequest(ctx, thread.SessionID, mention, text)
	if err := service.options.Sessions.StartHiddenTurn(ctx, thread.SessionID, TriggerStarted, text); err != nil {
		return store.Thread{}, err
	}
	service.postToMainChat(ctx, thread, api.ThreadEventStarted)
	service.Publish(ctx, thread.BotID)
	return thread, nil
}

func (service *Service) StartEmpty(ctx context.Context, botID string, startedBy string) (store.Thread, error) {
	if err := service.checkRoom(ctx, botID); err != nil {
		return store.Thread{}, err
	}
	thread, err := service.create(ctx, botID, UntitledThread, startedBy, "")
	if err != nil {
		return store.Thread{}, err
	}
	service.Publish(ctx, thread.BotID)
	return thread, nil
}

func checkStart(title string, text string) (string, string, error) {
	title = strings.TrimSpace(title)
	text = strings.TrimSpace(text)
	if title == "" || text == "" {
		return "", "", problem.New("A thread needs a title and what to do.")
	}
	if len([]rune(title)) > maxTitleCharacters {
		return "", "", problem.New("Keep the title under 80 characters.")
	}
	if len([]rune(text)) > maxRequestCharacters {
		return "", "", problem.New("Keep the request under 8000 characters.")
	}
	return title, text, nil
}

func (service *Service) checkRoom(ctx context.Context, botID string) error {
	settings, err := service.options.Store.ThreadSettings(ctx, botID)
	if err != nil {
		return err
	}
	open, err := service.openCount(ctx, botID)
	if err != nil {
		return err
	}
	if open >= settings.MaxOpen {
		return problem.New(fmt.Sprintf("This bot already has %d open threads, the most it may have. Finish one first.", open))
	}
	return nil
}

func (service *Service) openCount(ctx context.Context, botID string) (int, error) {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return 0, err
	}
	open := 0
	for _, thread := range threads {
		if isActive(thread.State) {
			open++
		}
	}
	return open, nil
}

func isActive(state store.ThreadState) bool {
	return state == store.ThreadOpen || state == store.ThreadReady
}

func (service *Service) create(ctx context.Context, botID string, title string, startedBy string, reported store.ThreadState) (store.Thread, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return store.Thread{}, err
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return store.Thread{}, fmt.Errorf("find bot chat: %w", err)
	}
	record, err := service.options.Sessions.CreateRunSession(ctx, chat, title)
	if err != nil {
		return store.Thread{}, fmt.Errorf("create thread session: %w", err)
	}
	now := service.options.Now()
	thread := store.Thread{
		ID:            newID(),
		BotID:         botID,
		SessionID:     record.ID,
		Title:         title,
		State:         store.ThreadOpen,
		StartedBy:     startedBy,
		ReportedState: reported,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := service.options.Store.CreateThread(ctx, thread); err != nil {
		return store.Thread{}, err
	}
	return thread, nil
}
