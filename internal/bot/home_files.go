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

const homeCommandTimeout = 30 * time.Second

func (service *Service) runInHome(ctx context.Context, botID string, line string, windowsLine string) (string, error) {
	if service.options.Machine == nil {
		return "", errors.New("the bot has no computer")
	}
	ctx, cancel := context.WithTimeout(ctx, homeCommandTimeout)
	defer cancel()
	process, err := service.options.Machine.Start(ctx, harness.MachineCommand{Line: line, WindowsLine: windowsLine, Directory: service.homeOf(botID)})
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
