package vault

import (
	"context"
	"fmt"
	"io"

	"github.com/irfnmzk/miko/internal/harness"
)

type guardedMachine struct {
	inner   harness.Machine
	botID   string
	service *Service
}

type scrubbedProcess struct {
	harness.MachineProcess
	botID   string
	service *Service
}

func (service *Service) Machines(inner harness.MachineFinder) harness.MachineFinder {
	return func(ctx context.Context, agentSessionID string) (harness.Machine, error) {
		machine, err := inner(ctx, agentSessionID)
		if err != nil {
			return nil, err
		}
		record, err := service.options.Store.SessionByHarnessSessionID(ctx, agentSessionID)
		if err != nil {
			return nil, fmt.Errorf("find the chat of agent session %s: %w", agentSessionID, err)
		}
		return guardedMachine{inner: machine, botID: record.BotID, service: service}, nil
	}
}

func (machine guardedMachine) ReadFile(ctx context.Context, path string) ([]byte, error) {
	content, err := machine.inner.ReadFile(ctx, path)
	if err != nil {
		return nil, err
	}
	return []byte(machine.service.scrub(machine.botID, string(content))), nil
}

func (machine guardedMachine) WriteFile(ctx context.Context, path string, content io.Reader) error {
	return machine.inner.WriteFile(ctx, path, content)
}

func (machine guardedMachine) Start(ctx context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	command.Secrets = machine.service.environment(machine.botID)
	process, err := machine.inner.Start(ctx, command)
	if err != nil {
		return nil, err
	}
	return scrubbedProcess{MachineProcess: process, botID: machine.botID, service: machine.service}, nil
}

func (process scrubbedProcess) Output() []byte {
	return []byte(process.service.scrub(process.botID, string(process.MachineProcess.Output())))
}

func (service *Service) ArmedEnvironment(botID string) []string {
	return service.environment(botID)
}

func (service *Service) Scrub(botID string, text string) string {
	return service.scrub(botID, text)
}
