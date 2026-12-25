package fleet

import (
	"context"
	"fmt"
	"io"

	"github.com/irfnmzk/miko/internal/agent/home"
	"github.com/irfnmzk/miko/internal/computer"
)

func (service *Service) isRestored(botID string, computerID string) bool {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	return service.saves.restored[botID] == computerID
}

func (service *Service) markRestored(botID string, computerID string) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	service.saves.restored[botID] = computerID
}

func (service *Service) forgetRestored(botID string) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	delete(service.saves.restored, botID)
	delete(service.saves.unsaved, botID)
}

func (service *Service) ensureRestored(ctx context.Context, botID string, computerID string, target *computer.Computer) error {
	if target.IsPC() {
		return service.ensurePCFolder(ctx, botID, computerID, target)
	}
	if service.isRestored(botID, computerID) {
		return nil
	}
	lock := service.saveLock(botID)
	lock.Lock()
	defer lock.Unlock()
	if service.isRestored(botID, computerID) {
		return nil
	}
	record, err := service.options.Store.BotSave(ctx, botID)
	if err != nil {
		return err
	}
	if record.SaveNumber == 0 {
		service.markRestored(botID, computerID)
		return nil
	}
	marker, err := target.SavedNumber(ctx, botID)
	if err != nil {
		return err
	}
	if marker < record.SaveNumber {
		if err := service.restoreOn(ctx, botID, target, record.SaveNumber); err != nil {
			return err
		}
	}
	service.markRestored(botID, computerID)
	return nil
}

func (service *Service) restoreOn(ctx context.Context, botID string, target *computer.Computer, saveNumber int) error {
	manifest, err := service.readSavedList(botID)
	if err != nil {
		return err
	}
	progress := service.restoreProgress(ctx, botID)
	defer service.finishRestore(ctx, botID)
	reader, writer := io.Pipe()
	go func() {
		writer.CloseWithError(home.WriteRestore(writer, service.SavedFolder(botID), manifest, saveNumber, progress))
	}()
	err = target.ImportBotHome(ctx, botID, reader)
	reader.CloseWithError(err)
	if err != nil {
		return fmt.Errorf("restore the bot's files: %w", err)
	}
	service.noticeRestored(ctx, botID, len(manifest))
	return nil
}

func (service *Service) noticeRestored(ctx context.Context, botID string, files int) {
	if service.sessions == nil {
		return
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return
	}
	service.sessions.AddNotice(ctx, bot.SessionID, fmt.Sprintf("Restored %d files from the last save.", files))
}
