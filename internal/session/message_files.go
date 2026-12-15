package session

import (
	"context"
	"encoding/json"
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
	if service.options.BotMachine == nil {
		return BotFile{}, files.ErrNotFound
	}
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
	location, err := service.messageFilePath(ctx, sessionID, payload.BotID, payload.Files[index])
	if err != nil {
		return BotFile{}, err
	}
	return service.readSmallFile(ctx, location)
}

func (service *Service) messageFilePath(ctx context.Context, sessionID string, botID string, filePath string) (string, error) {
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

func (service *Service) readSmallFile(ctx context.Context, location string) (BotFile, error) {
	size, err := service.fileSize(ctx, location)
	if err != nil {
		return BotFile{}, err
	}
	if size > MaxMessageFileBytes {
		return BotFile{}, ErrMessageFileTooLarge
	}
	content, err := service.options.BotMachine.ReadFile(ctx, location)
	if err != nil {
		return BotFile{}, err
	}
	return BotFile{Name: path.Base(filepath.ToSlash(location)), Content: content}, nil
}

func (service *Service) fileSize(ctx context.Context, location string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, fileSizeTimeout)
	defer cancel()
	process, err := service.options.BotMachine.Start(ctx, harness.MachineCommand{
		Line:      "stat -c %s -- " + shellQuote(filepath.Base(location)),
		Directory: filepath.Dir(location),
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
