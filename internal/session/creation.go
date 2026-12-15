package session

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	LocationBot   = "bot"
	LocationGroup = "group"
)

func (service *Service) CreateBotChat(ctx context.Context, cwd string, title string, selection api.SelectionRequest) (store.Session, error) {
	harnessID, err := service.validHarness(selection.Harness)
	if err != nil {
		return store.Session{}, err
	}
	now := service.options.Now()
	record := store.Session{
		ID:           newID(),
		Title:        title,
		Location:     LocationBot,
		Cwd:          cwd,
		Harness:      harnessID,
		Model:        selection.Model,
		ModelOptions: encodeOptions(selection.ModelOptions),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}

func (service *Service) CreateGroupChat(ctx context.Context, cwd string, title string) (store.Session, error) {
	now := service.options.Now()
	record := store.Session{ID: newID(), Title: title, Location: LocationGroup, Cwd: cwd, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}

func (service *Service) CreateRunSession(ctx context.Context, chat store.Session, title string) (store.Session, error) {
	now := service.options.Now()
	record := store.Session{
		ID:           newID(),
		Title:        title,
		Location:     LocationBot,
		Cwd:          chat.Cwd,
		Harness:      chat.Harness,
		Model:        chat.Model,
		ModelOptions: chat.ModelOptions,
		BotID:        chat.BotID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}
