package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	MaxMessageFileBytes = 25 << 20
	fileSizeTimeout     = 10 * time.Second
)

var ErrMessageFileTooLarge = problem.New("This file is larger than 25 MB, so it cannot be opened here.")

func (service *Service) ReadMessageFile(ctx context.Context, sessionID string, itemID string, index int) (BotFile, error) {
	item, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return BotFile{}, err
	}
	if item.SessionID != sessionID || item.Kind != store.ItemMessage {
		return BotFile{}, store.ErrNotFound
	}
	var payload messagePayload
	json.Unmarshal([]byte(item.Payload), &payload)
	if index < 0 || index >= len(payload.Files) {
		return BotFile{}, store.ErrNotFound
	}
	machine, err := service.messageFileMachine(ctx, sessionID, payload.BotID)
	if err != nil {
		return BotFile{}, err
	}
	location, err := service.messageFilePath(ctx, sessionID, payload.BotID, payload.Files[index])
	if err != nil {
		return BotFile{}, err
	}
	return readSmallFile(ctx, machine, location)
}

func (service *Service) messageFilePath(ctx context.Context, sessionID string, botID string, filePath string) (string, error) {
	if filepath.IsAbs(filePath) && service.botOnPC(ctx, sessionID, botID) {
		return filepath.Clean(filePath), nil
	}
	if path.IsAbs(filePath) {
		cleaned := path.Clean(filePath)
		if !strings.HasPrefix(cleaned, computer.BoxHome+"/") {
			return "", files.ErrOutsideRoot
		}
		return cleaned, nil
	}
	cleaned := path.Clean(filePath)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", files.ErrOutsideRoot
	}
	home, err := service.botHome(ctx, sessionID, botID)
	if err != nil {
		return "", err
	}
	return filepath.Join(home, filepath.FromSlash(cleaned)), nil
}

func (service *Service) botOnPC(ctx context.Context, sessionID string, botID string) bool {
	if service.options.OnPC == nil {
		return false
	}
	if botID == "" {
		record, err := service.options.Store.Session(ctx, sessionID)
		if err != nil {
			return false
		}
		botID = record.BotID
	}
	return botID != "" && service.options.OnPC(ctx, botID)
}

func (service *Service) botHome(ctx context.Context, sessionID string, botID string) (string, error) {
	if botID == "" {
		record, err := service.options.Store.Session(ctx, sessionID)
		if err != nil {
			return "", err
		}
		return record.Cwd, nil
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	record, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return "", err
	}
	return record.Cwd, nil
}

func (service *Service) messageFileMachine(ctx context.Context, sessionID string, botID string) (harness.Machine, error) {
	if botID == "" {
		record, err := service.options.Store.Session(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		botID = record.BotID
	}
	machine := service.botMachine(botID)
	if machine == nil {
		return nil, files.ErrNotFound
	}
	return machine, nil
}

func readSmallFile(ctx context.Context, machine harness.Machine, location string) (BotFile, error) {
	size, err := fileSize(ctx, machine, location)
	if errors.Is(err, files.ErrNotFound) {
		return readWithoutStat(ctx, machine, location)
	}
	if err != nil {
		return BotFile{}, err
	}
	if size > MaxMessageFileBytes {
		return BotFile{}, ErrMessageFileTooLarge
	}
	content, err := machine.ReadFile(ctx, location)
	if err != nil {
		return BotFile{}, err
	}
	return BotFile{Name: path.Base(filepath.ToSlash(location)), Content: content}, nil
}

func readWithoutStat(ctx context.Context, machine harness.Machine, location string) (BotFile, error) {
	content, err := machine.ReadFile(ctx, location)
	if errors.Is(err, harness.ErrFileNotFound) {
		return BotFile{}, files.ErrNotFound
	}
	if err != nil {
		return BotFile{}, err
	}
	if len(content) > MaxMessageFileBytes {
		return BotFile{}, ErrMessageFileTooLarge
	}
	return BotFile{Name: path.Base(filepath.ToSlash(location)), Content: content}, nil
}

func fileSize(ctx context.Context, machine harness.Machine, location string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, fileSizeTimeout)
	defer cancel()
	process, err := machine.Start(ctx, harness.MachineCommand{
		Line:      "stat -c %s -- " + shellQuote(baseName(location)),
		Directory: folderOf(location),
	})
	if err != nil {
		return 0, fmt.Errorf("check file size: %w", err)
	}
	select {
	case <-process.Done():
	case <-ctx.Done():
		process.Kill()
		return 0, fmt.Errorf("check file size: %w", ctx.Err())
	}
	if process.ExitCode() != 0 {
		return 0, files.ErrNotFound
	}
	size, err := strconv.ParseInt(strings.TrimSpace(string(process.Output())), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read file size: %w", err)
	}
	return size, nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func folderOf(location string) string {
	if strings.HasPrefix(location, "/") {
		return path.Dir(location)
	}
	return filepath.Dir(location)
}

func baseName(location string) string {
	if strings.HasPrefix(location, "/") {
		return path.Base(location)
	}
	return filepath.Base(location)
}
