package bot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
)

const homeCommandTimeout = 30 * time.Second

func (service *Service) readHomeFile(ctx context.Context, botID string, name string) string {
	location := filepath.Join(service.homeOf(botID), name)
	if service.options.Machine == nil {
		content, _ := os.ReadFile(location)
		return string(content)
	}
	content, _ := service.options.Machine.ReadFile(ctx, location)
	return string(content)
}

func (service *Service) writeHomeFile(ctx context.Context, botID string, name string, content string) error {
	location := filepath.Join(service.homeOf(botID), name)
	if service.options.Machine == nil {
		if err := os.MkdirAll(filepath.Dir(location), 0o700); err != nil {
			return err
		}
		return os.WriteFile(location, []byte(content), 0o600)
	}
	return service.options.Machine.WriteFile(ctx, location, strings.NewReader(content))
}

func (service *Service) runInHome(ctx context.Context, botID string, line string) (string, error) {
	if service.options.Machine == nil {
		return "", errors.New("the bot has no computer")
	}
	ctx, cancel := context.WithTimeout(ctx, homeCommandTimeout)
	defer cancel()
	process, err := service.options.Machine.Start(ctx, harness.MachineCommand{Line: line, Directory: service.homeOf(botID)})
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
	return computer.BotHome(botID)
}
