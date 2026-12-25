package fleet

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/agent/home"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	SaveQuietTime     = 5 * time.Minute
	saveCheckInterval = 30 * time.Second
	ShutdownSaveLimit = 30 * time.Second
	megabyte          = 1 << 20
)

var errOverStorage = problem.New("Not saved: over the storage limit")

type saves struct {
	mutex    sync.Mutex
	dirty    map[string]time.Time
	locks    map[string]*sync.Mutex
	restored map[string]string
	warned   map[string]bool
	unsaved  map[string]string
}

func newSaves() saves {
	return saves{dirty: map[string]time.Time{}, locks: map[string]*sync.Mutex{}, restored: map[string]string{}, warned: map[string]bool{}, unsaved: map[string]string{}}
}

func (service *Service) SavedFolder(botID string) string {
	return filepath.Join(service.options.HostRoot, botID, "saved")
}

func (service *Service) savedListPath(botID string) string {
	return filepath.Join(service.options.HostRoot, botID, "saved.list")
}

func (service *Service) markDirty(botID string) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	service.saves.dirty[botID] = service.options.Now()
}

func (service *Service) takeDirty(botID string) (time.Time, bool) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	since, found := service.saves.dirty[botID]
	delete(service.saves.dirty, botID)
	return since, found
}

func (service *Service) putBackDirty(botID string, since time.Time) {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	if _, newer := service.saves.dirty[botID]; !newer {
		service.saves.dirty[botID] = since
	}
}

func (service *Service) isDirty(botID string) bool {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	_, found := service.saves.dirty[botID]
	return found
}

func (service *Service) quietDirtyBots() []string {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	now := service.options.Now()
	quiet := []string{}
	for botID, since := range service.saves.dirty {
		if now.Sub(since) >= SaveQuietTime {
			quiet = append(quiet, botID)
		}
	}
	return quiet
}

func (service *Service) dirtyBots() []string {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	all := make([]string, 0, len(service.saves.dirty))
	for botID := range service.saves.dirty {
		all = append(all, botID)
	}
	return all
}

func (service *Service) saveLock(botID string) *sync.Mutex {
	service.saves.mutex.Lock()
	defer service.saves.mutex.Unlock()
	lock, found := service.saves.locks[botID]
	if !found {
		lock = &sync.Mutex{}
		service.saves.locks[botID] = lock
	}
	return lock
}

func (service *Service) WatchSaves(ctx context.Context) {
	if neverSaved, err := service.options.Store.BotsWithComputerNeverSaved(ctx); err == nil {
		for _, botID := range neverSaved {
			service.markDirty(botID)
		}
	}
	ticker := time.NewTicker(saveCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		service.SaveQuietBots(ctx)
	}
}

func (service *Service) SaveQuietBots(ctx context.Context) {
	for _, botID := range service.quietDirtyBots() {
		if service.botBusy(ctx, botID) || service.isMoving(botID) || service.isAsleep(ctx, botID) {
			continue
		}
		service.SaveBot(ctx, botID)
	}
}

func (service *Service) SaveDirtyBots(ctx context.Context) error {
	failed := []error{}
	for _, botID := range service.dirtyBots() {
		if service.isAsleep(ctx, botID) {
			continue
		}
		failed = append(failed, service.SaveBot(ctx, botID))
	}
	return errors.Join(failed...)
}

func (service *Service) saveDirtyOn(ctx context.Context, computerID string) bool {
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil {
		return false
	}
	saved := true
	for _, botID := range botIDs {
		if !service.isDirty(botID) {
			continue
		}
		if service.SaveBot(ctx, botID) != nil {
			saved = false
		}
	}
	return saved
}

func (service *Service) SaveBot(ctx context.Context, botID string) error {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return err
	}
	if computerID == "" {
		service.takeDirty(botID)
		return nil
	}
	target, err := service.computer(ctx, computerID)
	if err != nil {
		return err
	}
	return service.saveOn(ctx, botID, computerID, target)
}

func (service *Service) saveOn(ctx context.Context, botID string, computerID string, target *computer.Computer) error {
	if target.IsPC() {
		service.takeDirty(botID)
		return nil
	}
	if err := service.ensureCloudAwake(ctx, computerID, target); err != nil {
		return err
	}
	if err := service.ensureRestored(ctx, botID, computerID, target); err != nil {
		return err
	}
	lock := service.saveLock(botID)
	lock.Lock()
	defer lock.Unlock()
	since, wasDirty := service.takeDirty(botID)
	err := service.runSave(ctx, botID, target)
	if err != nil {
		if wasDirty {
			service.putBackDirty(botID, since)
		}
		service.options.Store.RecordBotSaveError(ctx, botID, describe(err))
	}
	service.botChanged(ctx, botID)
	return err
}

func (service *Service) runSave(ctx context.Context, botID string, target *computer.Computer) error {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	budget, err := service.storageBudget(ctx, bot)
	if err != nil {
		return err
	}
	previous, err := service.readSavedList(botID)
	if err != nil {
		return err
	}
	last, err := service.options.Store.BotSave(ctx, botID)
	if err != nil {
		return err
	}
	current, err := service.streamSave(ctx, botID, target, previous, last.SaveNumber, budget.left)
	if errors.Is(err, computer.ErrHomeNotRestored) {
		service.forgetRestored(botID)
	}
	if errors.Is(err, home.ErrTooLarge) {
		service.warnOverStorage(ctx, bot)
		return errOverStorage
	}
	if err != nil {
		return err
	}
	if err := service.writeSavedList(botID, current); err != nil {
		return err
	}
	return service.finishSave(ctx, bot, target, current, budget)
}

func (service *Service) streamSave(ctx context.Context, botID string, target *computer.Computer, previous home.Manifest, lastSave int, maxBytes int64) (home.Manifest, error) {
	var list bytes.Buffer
	if err := home.WriteManifest(&list, previous); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(service.SavedFolder(botID), 0o700); err != nil {
		return nil, fmt.Errorf("make the saved folder: %w", err)
	}
	reader, writer := io.Pipe()
	saved := make(chan error, 1)
	go func() {
		err := target.SaveHome(ctx, botID, list.Bytes(), lastSave, writer)
		writer.CloseWithError(err)
		saved <- err
	}()
	current, applyErr := home.Apply(reader, service.SavedFolder(botID), previous, maxBytes, service.saveProgress(ctx, botID))
	reader.CloseWithError(applyErr)
	saveErr := <-saved
	if applyErr != nil {
		return nil, applyErr
	}
	return current, saveErr
}

func (service *Service) finishSave(ctx context.Context, bot store.Bot, target *computer.Computer, current home.Manifest, budget storageBudget) error {
	record, err := service.options.Store.BotSave(ctx, bot.ID)
	if err != nil {
		return err
	}
	number := record.SaveNumber + 1
	if err := target.WriteSavedNumber(ctx, bot.ID, number); err != nil {
		return err
	}
	save := store.BotSave{BotID: bot.ID, SaveNumber: number, Bytes: current.Bytes(), Files: len(current), SavedAt: service.options.Now()}
	if err := service.options.Store.RecordBotSave(ctx, save); err != nil {
		return err
	}
	if budget.limited && budget.usedByOthers+save.Bytes > budget.limit {
		service.warnOverStorage(ctx, bot)
	} else {
		service.clearStorageWarning(bot.ID)
	}
	return nil
}
