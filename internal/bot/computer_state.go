package bot

import (
	"context"
	"errors"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/fleet"
)

func (service *Service) computerState(botID string) api.ComputerState {
	service.mutex.Lock()
	waking := service.waking[botID]
	service.mutex.Unlock()
	if waking || service.cloudState(context.Background(), botID).Step != "" {
		return api.ComputerWaking
	}
	if service.options.Computers != nil && service.options.Computers.OnPC(context.Background(), botID) {
		return api.ComputerOnPC
	}
	if service.options.Screen.Awake != nil && service.options.Screen.Awake(botID) {
		return api.ComputerAwake
	}
	return api.ComputerSleeping
}

func (service *Service) cloudState(ctx context.Context, botID string) fleet.CloudState {
	if service.options.Computers == nil {
		return fleet.CloudState{}
	}
	return service.options.Computers.CloudStateOfBot(ctx, botID)
}

func (service *Service) computerStep(botID string, cloud fleet.CloudState) string {
	if cloud.Step != "" || service.options.Computers == nil {
		return cloud.Step
	}
	return service.options.Computers.RestoreStep(botID)
}

func (service *Service) WakeComputer(ctx context.Context, botID string) error {
	if service.options.Screen.Wake == nil {
		return errors.New("this workspace has no bot computer")
	}
	token, err := service.ScreenToken(ctx, botID)
	if err != nil {
		return err
	}
	if !service.startWaking(botID) {
		return nil
	}
	service.ComputerChanged(ctx, botID)
	err = service.options.Screen.Wake(ctx, botID, token)
	service.finishWaking(botID)
	service.ComputerChanged(ctx, botID)
	return err
}

func (service *Service) startWaking(botID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.waking[botID] {
		return false
	}
	service.waking[botID] = true
	return true
}

func (service *Service) finishWaking(botID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.waking, botID)
}

func (service *Service) ComputerChanged(ctx context.Context, botID string) {
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil || !record.ArchivedAt.IsZero() {
		return
	}
	service.publish(ctx, record)
}

func (service *Service) wakeForTakeover(ctx context.Context, botID string) {
	state := service.computerState(botID)
	if state == api.ComputerOnPC {
		go service.options.Computers.StartPCBrowser(context.WithoutCancel(ctx), botID)
		return
	}
	if service.options.Screen.Wake == nil || state == api.ComputerAwake {
		return
	}
	service.WakeComputer(ctx, botID)
}

func (service *Service) cameBackOnline(botID string, offlineNow bool) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if offlineNow {
		service.toldOffline[botID] = true
		return false
	}
	if !service.toldOffline[botID] {
		return false
	}
	delete(service.toldOffline, botID)
	return true
}
