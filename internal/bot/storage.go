package bot

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) storageText(ctx context.Context, record store.Bot) (string, bool) {
	if service.options.Computers == nil {
		return "", false
	}
	use, err := service.options.Computers.StorageOf(ctx, record.OwnerID)
	if err != nil {
		return "", false
	}
	return use.Line(), use.Warning()
}

func (service *Service) saveState(ctx context.Context, botID string) api.BotSave {
	record, err := service.options.Store.BotSave(ctx, botID)
	if err != nil {
		return api.BotSave{}
	}
	state := api.BotSave{Bytes: record.Bytes, Files: record.Files, Error: record.Error}
	if !record.SavedAt.IsZero() {
		state.SavedAt = record.SavedAt.UTC().Format(time.RFC3339)
	}
	return state
}
