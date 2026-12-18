package fleet

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
)

type botMachine struct {
	service *Service
	botID   string
}

func (service *Service) ForBot(botID string) harness.Machine {
	return botMachine{service: service, botID: botID}
}

func (service *Service) ForAgentSession(ctx context.Context, agentSessionID string) (harness.Machine, error) {
	record, err := service.options.Store.SessionByHarnessSessionID(ctx, agentSessionID)
	if err != nil {
		return nil, fmt.Errorf("find the chat of agent session %s: %w", agentSessionID, err)
	}
	if record.BotID == "" {
		return nil, errors.New("this chat has no computer")
	}
	return service.ForBot(record.BotID), nil
}

func (service *Service) ShellForFolder(ctx context.Context, folder string) string {
	botID, found := computer.BotOfPath(service.options.HostRoot, folder)
	if !found {
		return harness.ShellBash
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return harness.ShellBash
	}
	onComputer, err := service.options.Store.Computer(ctx, computerID)
	if err != nil || !onComputer.PC() || pcSystem(onComputer) != "windows" {
		return harness.ShellBash
	}
	return harness.ShellPowerShell
}

func (machine botMachine) ReadFile(ctx context.Context, path string) ([]byte, error) {
	target, err := machine.service.workingComputer(ctx, machine.botID)
	if err != nil {
		return nil, err
	}
	return target.ReadFile(ctx, path)
}

func (machine botMachine) WriteFile(ctx context.Context, path string, content io.Reader) error {
	target, err := machine.service.workingComputer(ctx, machine.botID)
	if err != nil {
		return err
	}
	machine.service.markDirty(machine.botID)
	return target.WriteFile(ctx, path, content)
}

func (machine botMachine) Start(ctx context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	target, err := machine.service.workingComputer(ctx, machine.botID)
	if err != nil {
		return nil, err
	}
	machine.service.markDirty(machine.botID)
	return target.Start(ctx, command)
}

func (service *Service) ReadFile(ctx context.Context, path string) ([]byte, error) {
	botID, err := service.botOfPath(path)
	if err != nil {
		return nil, err
	}
	return service.ForBot(botID).ReadFile(ctx, path)
}

func (service *Service) WriteFile(ctx context.Context, path string, content io.Reader) error {
	botID, err := service.botOfPath(path)
	if err != nil {
		return err
	}
	return service.ForBot(botID).WriteFile(ctx, path, content)
}

func (service *Service) Start(ctx context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	botID, err := service.botOfPath(command.Directory)
	if err != nil {
		return nil, err
	}
	return service.ForBot(botID).Start(ctx, command)
}

func (service *Service) botOfPath(path string) (string, error) {
	botID, found := computer.BotOfPath(service.options.HostRoot, path)
	if !found {
		return "", fmt.Errorf("%s is not in a bot's folder", path)
	}
	return botID, nil
}

func (service *Service) Reach(ctx context.Context, botID string) error {
	target, err := service.computerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	return target.Reachable(ctx)
}
