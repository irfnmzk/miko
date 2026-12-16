package fleet

import (
	"context"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/store"
)

const storageWarnPercent = 80

type storageBudget struct {
	limited      bool
	limit        int64
	usedByOthers int64
	left         int64
}

type StorageUse struct {
	Used    int64
	Limit   int64
	Limited bool
}

func (service *Service) storageBudget(ctx context.Context, bot store.Bot) (storageBudget, error) {
	owner, err := service.options.Store.Member(ctx, bot.OwnerID)
	if errors.Is(err, store.ErrNotFound) {
		return storageBudget{}, nil
	}
	if err != nil {
		return storageBudget{}, err
	}
	if owner.IsOwner() {
		return storageBudget{}, nil
	}
	used, err := service.options.Store.MemberStorageBytes(ctx, bot.OwnerID)
	if err != nil {
		return storageBudget{}, err
	}
	own, err := service.options.Store.BotSave(ctx, bot.ID)
	if err != nil {
		return storageBudget{}, err
	}
	budget := storageBudget{limited: true, limit: int64(owner.StorageLimitMB) * megabyte, usedByOthers: used - own.Bytes}
	budget.left = budget.limit - budget.usedByOthers
	if budget.left <= 0 {
		service.warnOverStorage(ctx, bot)
		return storageBudget{}, errOverStorage
	}
	return budget, nil
}

func (service *Service) StorageOf(ctx context.Context, memberID string) (StorageUse, error) {
	owner, err := service.options.Store.Member(ctx, memberID)
	if err != nil {
		return StorageUse{}, err
	}
	used, err := service.options.Store.MemberStorageBytes(ctx, memberID)
	if err != nil {
		return StorageUse{}, err
	}
	return StorageUse{Used: used, Limit: int64(owner.StorageLimitMB) * megabyte, Limited: !owner.IsOwner()}, nil
}

func (use StorageUse) Warning() bool {
	return use.Limited && use.Limit > 0 && use.Used*100 >= use.Limit*storageWarnPercent
}

func (use StorageUse) Line() string {
	if !use.Limited {
		return fmt.Sprintf("Home: %s saved for all your bots.", sizeText(use.Used))
	}
	line := fmt.Sprintf("Home: %s of %s saved for all your bots.", sizeText(use.Used), sizeText(use.Limit))
	if use.Used > use.Limit {
		return line + " Not saved: over the storage limit. Your work on the computer goes on, but it is not backed up: delete old clones and build folders, or list paths in ~/.mikoignore."
	}
	if use.Limit > 0 && use.Used*100 >= use.Limit*storageWarnPercent {
		return line + " Close to the limit: delete old clones and build folders, or list paths in ~/.mikoignore (gitignore syntax) to keep them out of the save."
	}
	return line
}

func sizeText(bytes int64) string {
	switch {
	case bytes >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(bytes)/(1<<30))
	case bytes >= megabyte:
		return fmt.Sprintf("%d MB", bytes/megabyte)
	case bytes >= 1<<10:
		return fmt.Sprintf("%d KB", bytes/(1<<10))
	}
	return fmt.Sprintf("%d B", bytes)
}

func (service *Service) warnOverStorage(ctx context.Context, bot store.Bot) {
	service.saves.mutex.Lock()
	warned := service.saves.warned[bot.ID]
	service.saves.warned[bot.ID] = true
	service.saves.mutex.Unlock()
	if warned || service.sessions == nil {
		return
	}
	service.sessions.AddNotice(ctx, bot.SessionID, "Not saved: over the storage limit. Work on the computer goes on, but it is not backed up until space is freed.")
}

func (service *Service) clearStorageWarning(botID string) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	delete(service.saves.warned, botID)
}
