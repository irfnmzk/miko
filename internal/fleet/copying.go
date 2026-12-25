package fleet

import (
	"context"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/agent/home"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
)

const copyReportInterval = time.Second

type copies struct {
	listeners map[string]computer.Progress
	restores  map[string]string
}

func newCopies() copies {
	return copies{listeners: map[string]computer.Progress{}, restores: map[string]string{}}
}

func (service *Service) listenToCopy(botID string, listener computer.Progress) func() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.copies.listeners[botID] = listener
	return func() {
		service.mutex.Lock()
		defer service.mutex.Unlock()
		delete(service.copies.listeners, botID)
	}
}

func (service *Service) RestoreStep(botID string) string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.copies.restores[botID]
}

func (service *Service) saveProgress(ctx context.Context, botID string) home.Progress {
	return service.everySecond(func(copied int64, total int64) {
		if service.recordMoveCopy(botID, copied, total) {
			service.botChanged(ctx, botID)
		}
	})
}

func (service *Service) restoreProgress(ctx context.Context, botID string) home.Progress {
	return service.everySecond(func(copied int64, total int64) {
		if !service.recordMoveCopy(botID, copied, total) {
			service.setRestoreStep(botID, copyText(copied, total)+"…")
		}
		service.botChanged(ctx, botID)
	})
}

func (service *Service) finishRestore(ctx context.Context, botID string) {
	service.setRestoreStep(botID, "")
	service.botChanged(ctx, botID)
}

func (service *Service) setRestoreStep(botID string, step string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if step == "" {
		delete(service.copies.restores, botID)
		return
	}
	service.copies.restores[botID] = step
}

func (service *Service) recordMoveCopy(botID string, copied int64, total int64) bool {
	service.mutex.Lock()
	state, moving := service.moves[botID]
	if !moving || state.Step != api.MoveCopying {
		service.mutex.Unlock()
		return false
	}
	state.CopiedBytes, state.TotalBytes = copied, total
	service.moves[botID] = state
	listener := service.copies.listeners[botID]
	service.mutex.Unlock()
	if listener != nil {
		listener(copyText(copied, total))
	}
	return true
}

func (service *Service) everySecond(report home.Progress) home.Progress {
	var last time.Time
	return func(copied int64, total int64) {
		now := service.options.Now()
		if copied != total && now.Sub(last) < copyReportInterval {
			return
		}
		last = now
		report(copied, total)
	}
}

func copyText(copied int64, total int64) string {
	if total <= 0 {
		return fmt.Sprintf("Copying the home folder: %s", sizeText(copied))
	}
	return fmt.Sprintf("Copying the home folder: %s of %s", sizeText(copied), sizeText(max(copied, total)))
}
