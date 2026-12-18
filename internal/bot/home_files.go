package bot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	homeCommandTimeout = 30 * time.Second
	gitCommandTimeout  = 10 * time.Minute
)

func (service *Service) runInHome(ctx context.Context, botID string, line string, windowsLine string) (string, error) {
	return service.runCommandInHome(ctx, botID, harness.MachineCommand{Line: line, WindowsLine: windowsLine}, homeCommandTimeout)
}

func (service *Service) RunGitInHome(ctx context.Context, botID string, line string, windowsLine string) (string, error) {
	command := harness.MachineCommand{Line: line, WindowsLine: windowsLine}
	if service.options.Vault != nil {
		command.Secrets = service.options.Vault.ArmedEnvironment(botID)
	}
	output, err := service.runCommandInHome(ctx, botID, command, gitCommandTimeout)
	if service.options.Vault != nil {
		output = service.options.Vault.Scrub(botID, output)
	}
	return output, err
}

func (service *Service) runCommandInHome(ctx context.Context, botID string, command harness.MachineCommand, timeout time.Duration) (string, error) {
	if service.options.Machine == nil {
		return "", errors.New("the bot has no computer")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command.Directory = service.homeOf(botID)
	process, err := service.options.Machine.Start(ctx, command)
	if err != nil {
		return "", fmt.Errorf("run in bot home: %w", err)
	}
	select {
	case <-process.Done():
	case <-ctx.Done():
		process.Kill()
		return "", fmt.Errorf("run in bot home: %w", ctx.Err())
	}
	output := string(bytes.TrimRight(process.Output(), "\n"))
	if process.ExitCode() != 0 {
		return output, fmt.Errorf("run in bot home: exit %d", process.ExitCode())
	}
	return output, nil
}

func (service *Service) workingHome(botID string) string {
	if service.options.Machine == nil {
		return service.homeOf(botID)
	}
	if service.options.Computers != nil {
		if home, onPC := service.options.Computers.PCHome(context.Background(), botID); onPC {
			return home
		}
	}
	return computer.BotHome(botID)
}
