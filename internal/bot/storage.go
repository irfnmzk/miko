package bot

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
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

func (service *Service) unsavedText(botID string, input promptInput) string {
	if service.options.Computers == nil || input.OnPC || input.Offline != "" {
		return ""
	}
	return service.options.Computers.UnsavedLine(botID)
}

func (service *Service) checkUnsaved(ctx context.Context, botID string) {
	if service.options.Computers == nil {
		return
	}
	if err := service.options.Computers.CheckUnsaved(ctx, botID); err != nil && !computer.IsOffline(err) && !errors.Is(err, computer.ErrNoComputer) {
		log.Printf("list what isn't saved for bot %s: %v", botID, err)
	}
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
