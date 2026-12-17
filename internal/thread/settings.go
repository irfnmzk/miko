package thread

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxCloseWaitingDays   = 90
	neverCloseWaitingDays = 0
)

func (service *Service) Settings(ctx context.Context, botID string) api.ThreadSettings {
	settings, err := service.options.Store.ThreadSettings(ctx, botID)
	if err != nil {
		settings = store.DefaultThreadSettings()
	}
	return api.ThreadSettings{CloseWaitingDays: settings.CloseWaitingDays}
}

func (service *Service) SaveSettings(ctx context.Context, botID string, settings api.ThreadSettings) error {
	if settings.CloseWaitingDays < neverCloseWaitingDays || settings.CloseWaitingDays > maxCloseWaitingDays {
		return problem.New("Close waiting tasks after 0 to 90 days; 0 means never.")
	}
	return service.options.Store.SaveThreadSettings(ctx, botID, store.ThreadSettings{CloseWaitingDays: settings.CloseWaitingDays})
}
