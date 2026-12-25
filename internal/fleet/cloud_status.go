package fleet

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	wakingStep     = "Waking the computer…"
	newSandboxStep = "Starting a new Kiro sandbox…"
)

const lostSandboxNotice = "This computer's Kiro sandbox was gone, so miko is starting a new one. Files come back from the last save."

type CloudState struct {
	Step    string
	Problem string
}

func (service *Service) setCloudStep(computerID string, step string) {
	service.sandboxes.mutex.Lock()
	changed := service.sandboxes.steps[computerID] != step
	service.sandboxes.steps[computerID] = step
	if step != "" {
		delete(service.sandboxes.problems, computerID)
	}
	service.sandboxes.mutex.Unlock()
	if changed {
		service.cloudChanged(computerID)
	}
}

func (service *Service) finishCloudWake(computerID string, err error) {
	service.sandboxes.mutex.Lock()
	delete(service.sandboxes.steps, computerID)
	if err == nil {
		delete(service.sandboxes.problems, computerID)
	} else {
		service.sandboxes.problems[computerID] = cloudMessage(err)
	}
	service.sandboxes.mutex.Unlock()
	service.cloudChanged(computerID)
}

func (service *Service) cloudStateOf(computerID string) CloudState {
	service.sandboxes.mutex.Lock()
	defer service.sandboxes.mutex.Unlock()
	return CloudState{Step: service.sandboxes.steps[computerID], Problem: service.sandboxes.problems[computerID]}
}

func (service *Service) CloudStateOfBot(ctx context.Context, botID string) CloudState {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" || !service.isCloudComputer(computerID) {
		return CloudState{}
	}
	return service.cloudStateOf(computerID)
}

func (service *Service) cloudChanged(computerID string) {
	service.publishChanged()
	botIDs, err := service.options.Store.BotsOnComputer(service.watching, computerID)
	if err != nil {
		return
	}
	for _, botID := range botIDs {
		service.botChanged(service.watching, botID)
	}
}

func (service *Service) cloudStatus(record store.Computer) api.ComputerStatus {
	if service.cloudStateOf(record.ID).Step != "" {
		return api.ComputerStarting
	}
	if service.isConnected(record.ID) {
		return api.ComputerOnline
	}
	return api.ComputerAsleep
}

func (service *Service) tellBotsSandboxLost(ctx context.Context, computerID string) {
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil || service.sessions == nil {
		return
	}
	for _, botID := range botIDs {
		if bot, err := service.options.Store.Bot(ctx, botID); err == nil {
			service.sessions.AddNotice(ctx, bot.SessionID, lostSandboxNotice)
		}
	}
}

func cloudMessage(err error) string {
	if errors.Is(err, context.Canceled) {
		return ""
	}
	message := describe(err)
	lower := strings.ToLower(message)
	if strings.Contains(lower, "pull the computer image") || strings.Contains(lower, "install kiro") {
		return message + " The Kiro account needs open internet: turn it on in the account's Kiro settings."
	}
	return message
}

func notJoinedProblem(server string) error {
	return fmt.Errorf("%w: %w", computer.ErrOffline, problem.New(fmt.Sprintf("The Kiro sandbox started, but its computer couldn't reach miko at %s. Check that this address opens from the internet.", server)))
}
