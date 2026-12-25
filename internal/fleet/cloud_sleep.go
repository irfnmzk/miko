package fleet

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
)

const (
	cloudIdleAfter  = 10 * time.Minute
	cloudSleepLimit = 10 * time.Second
	cloudWarmLimit  = 5 * time.Minute
	cloudFirstStart = 10 * time.Minute
)

func (service *Service) computerToUse(ctx context.Context, botID string) (*computer.Computer, error) {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil || target.IsPC() || !service.isCloudBot(ctx, botID) {
		return target, err
	}
	return service.workingComputer(ctx, botID)
}

func (service *Service) isCloudBot(ctx context.Context, botID string) bool {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	return err == nil && computerID != "" && service.isCloudComputer(computerID)
}

func (service *Service) ensureCloudAwake(ctx context.Context, computerID string, target *computer.Computer) error {
	if !service.isCloudComputer(computerID) {
		return nil
	}
	return target.Ensure(ctx)
}

func (service *Service) isAsleep(ctx context.Context, botID string) bool {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" || !service.isCloudComputer(computerID) {
		return false
	}
	return !service.isConnected(computerID)
}

func (service *Service) watchCloudComputer(computerID string) {
	service.sandboxes.mutex.Lock()
	known := service.sandboxes.seen[computerID]
	service.sandboxes.seen[computerID] = true
	service.sandboxes.mutex.Unlock()
	if _, err := service.computer(service.watching, computerID); err != nil {
		log.Printf("watch cloud computer %s: %v", computerID, err)
		return
	}
	go service.setUpCloudComputer(service.watching, computerID)
	if known {
		return
	}
	botIDs, err := service.options.Store.BotsOnComputer(service.watching, computerID)
	if err != nil {
		return
	}
	for _, botID := range botIDs {
		service.markDirty(botID)
	}
}

func (service *Service) readyToSleep(ctx context.Context, computerID string) bool {
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil {
		return false
	}
	for _, botID := range botIDs {
		if service.botBusy(ctx, botID) || service.isMoving(botID) {
			return false
		}
	}
	for _, botID := range botIDs {
		if !service.isDirty(botID) {
			continue
		}
		if err := service.SaveBot(ctx, botID); err != nil && !errors.Is(err, errOverStorage) {
			return false
		}
	}
	return true
}

func (service *Service) finishSleep(ctx context.Context, computerID string) error {
	ctx, cancel := context.WithTimeout(ctx, cloudSleepLimit)
	defer cancel()
	ticker := time.NewTicker(cloudJoinCheck)
	defer ticker.Stop()
	for service.isConnected(computerID) {
		select {
		case <-ctx.Done():
			service.dropTunnel(computerID)
			return nil
		case <-ticker.C:
		}
	}
	return nil
}

func (service *Service) WarmUp(computerID string) {
	ctx, cancel := context.WithTimeout(service.watching, cloudWarmLimit)
	defer cancel()
	opened, err := service.computer(ctx, computerID)
	if err == nil {
		err = opened.Ensure(ctx)
	}
	if err != nil {
		log.Printf("wake cloud computer %s: %s", computerID, describe(err))
	}
}

func (service *Service) bringUpCloud(computerID string) {
	ctx, cancel := context.WithTimeout(service.watching, cloudFirstStart)
	defer cancel()
	if err := service.bringUp(ctx, computerID, func(string) {}); err != nil {
		log.Printf("start cloud computer %s: %s", computerID, describe(err))
	}
}
