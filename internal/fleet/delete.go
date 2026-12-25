package fleet

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	stopWait      = 30 * time.Second
	stopCheckStep = 200 * time.Millisecond
)

var errNoContainerToWake = errors.New("no container to wake")

type DeleteOptions struct {
	StopBots bool
	Force    bool
}

func (service *Service) DeleteComputer(ctx context.Context, computerID string, options DeleteOptions) error {
	record, err := service.ownComputer(ctx, computerID)
	if err != nil {
		return err
	}
	if record.ID == store.ThisPCID {
		return problem.New("This PC stays while miko runs in the desktop app.")
	}
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil {
		return err
	}
	if err := service.stopBotsForDelete(ctx, botIDs, options.StopBots); err != nil {
		return err
	}
	if err := service.saveBotsForDelete(ctx, botIDs, options.Force); err != nil {
		return err
	}
	if err := service.removeForDelete(ctx, record, options.Force); err != nil {
		return err
	}
	if err := service.takeBotsOff(ctx, botIDs); err != nil {
		return err
	}
	if err := service.options.Store.DeleteComputer(ctx, computerID); err != nil {
		return err
	}
	service.forget(computerID)
	service.dropTunnel(computerID)
	service.publishChanged()
	return nil
}

func (service *Service) stopBotsForDelete(ctx context.Context, botIDs []string, stop bool) error {
	busy := service.busyBots(ctx, botIDs)
	if len(busy) == 0 {
		return nil
	}
	if !stop {
		return problem.WithCode(string(api.ErrorBotsWorking), "A bot on this computer is working.")
	}
	for _, botID := range busy {
		if err := service.stopBot(ctx, botID); err != nil {
			return fmt.Errorf("stop bot %s: %w", botID, err)
		}
	}
	return service.waitUntilIdle(ctx, botIDs)
}

func (service *Service) busyBots(ctx context.Context, botIDs []string) []string {
	busy := []string{}
	for _, botID := range botIDs {
		if service.botBusy(ctx, botID) {
			busy = append(busy, botID)
		}
	}
	return busy
}

func (service *Service) waitUntilIdle(ctx context.Context, botIDs []string) error {
	deadline := time.Now().Add(stopWait)
	for len(service.busyBots(ctx, botIDs)) > 0 {
		if time.Now().After(deadline) {
			return problem.New("A bot on this computer didn't stop in time. Try again in a moment.")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(stopCheckStep):
		}
	}
	return nil
}

func (service *Service) saveBotsForDelete(ctx context.Context, botIDs []string, force bool) error {
	for _, botID := range botIDs {
		err := service.saveForDelete(ctx, botID)
		if err != nil && !force {
			return problem.WithCode(string(api.ErrorNeedsForce), fmt.Sprintf("Couldn't save the files of a bot on this computer: %s", describe(err)))
		}
		if err != nil {
			log.Printf("computer delete: bot %s keeps its last save: %v", botID, err)
		}
	}
	return nil
}

func (service *Service) saveForDelete(ctx context.Context, botID string) error {
	err := service.SaveBot(ctx, botID)
	if err == nil {
		return nil
	}
	if service.wakeBotComputer(ctx, botID) != nil {
		return err
	}
	return service.SaveBot(ctx, botID)
}

func (service *Service) wakeBotComputer(ctx context.Context, botID string) error {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return err
	}
	opened, err := service.computer(ctx, computerID)
	if err != nil {
		return err
	}
	if opened.IsPC() || opened.IsStandalone() {
		return errNoContainerToWake
	}
	return opened.Ensure(ctx)
}

func (service *Service) removeForDelete(ctx context.Context, record store.Computer, force bool) error {
	if record.Standalone() || record.PC() {
		return nil
	}
	err := service.removeContainerAndVolume(ctx, record)
	if err != nil && !force {
		return problem.WithCode(string(api.ErrorNeedsForce), removeFailure(err))
	}
	if err != nil {
		log.Printf("computer delete: %s stays on its machine: %v", record.ID, err)
	}
	return nil
}

func (service *Service) takeBotsOff(ctx context.Context, botIDs []string) error {
	for _, botID := range botIDs {
		service.forgetRestored(botID)
		if err := service.options.Store.SetBotComputer(ctx, botID, ""); err != nil {
			return err
		}
		service.botChanged(ctx, botID)
	}
	return nil
}

func removeFailure(err error) string {
	if message, known := problem.Message(err); known {
		return message
	}
	return fmt.Sprintf("Couldn't remove the computer from its machine: %s", err)
}
