package thread

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxOpenLimit        = 10
	maxCloseReadyDays   = 90
	neverCloseReadyDays = 0
)

func (service *Service) Settings(ctx context.Context, botID string) api.ThreadSettings {
	settings, err := service.options.Store.ThreadSettings(ctx, botID)
	if err != nil {
		settings = store.DefaultThreadSettings()
	}
	return api.ThreadSettings{AskFirst: settings.AskFirst, MaxOpen: settings.MaxOpen, CloseReadyDays: settings.CloseReadyDays}
}

func (service *Service) SaveSettings(ctx context.Context, botID string, settings api.ThreadSettings) error {
	if settings.MaxOpen < 1 || settings.MaxOpen > maxOpenLimit {
		return problem.New("Open threads must be between 1 and 10.")
	}
	if settings.CloseReadyDays < neverCloseReadyDays || settings.CloseReadyDays > maxCloseReadyDays {
		return problem.New("Close ready threads after 0 to 90 days; 0 means never.")
	}
	return service.options.Store.SaveThreadSettings(ctx, botID, store.ThreadSettings{
		AskFirst:       settings.AskFirst,
		MaxOpen:        settings.MaxOpen,
		CloseReadyDays: settings.CloseReadyDays,
	})
}
