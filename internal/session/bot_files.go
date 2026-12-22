package session

import (
	"context"
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/harness"
)

type BotFile struct {
	Name    string
	Content []byte
}

func (service *Service) ReadPublishedBotFile(sessionID string, relativePath string) (BotFile, bool, error) {
	clean := cleanPagePath(relativePath)
	if clean == "" {
		return BotFile{}, true, files.ErrNotFound
	}
	if page, found := service.pageCopy(sessionID, clean); found {
		return page, true, nil
	}
	return BotFile{}, true, files.ErrNotFound
}

func (service *Service) ReadBotFile(ctx context.Context, sessionID string, relativePath string) (BotFile, bool, error) {
	page, isBot, err := service.readLiveBotFile(ctx, sessionID, relativePath)
	if err == nil || !isBot {
		return page, isBot, err
	}
	if kept, found := service.pageCopy(sessionID, cleanPagePath(relativePath)); found {
		return kept, true, nil
	}
	return page, isBot, err
}

func (service *Service) readLiveBotFile(ctx context.Context, sessionID string, relativePath string) (BotFile, bool, error) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return BotFile{}, false, err
	}
	machine := service.botMachine(record.BotID)
	if record.Location != LocationBot || machine == nil {
		return BotFile{}, false, nil
	}
	clean := strings.TrimPrefix(path.Clean("/"+relativePath), "/")
	if clean == "" {
		return BotFile{}, true, files.ErrNotFound
	}
	content, err := machine.ReadFile(ctx, filepath.Join(record.Cwd, filepath.FromSlash(clean)))
	if errors.Is(err, harness.ErrFileNotFound) {
		return BotFile{}, true, files.ErrNotFound
	}
	if err != nil {
		return BotFile{}, true, err
	}
	return BotFile{Name: path.Base(clean), Content: content}, true, nil
}

func (service *Service) botMachine(botID string) harness.Machine {
	if service.options.BotMachine == nil || botID == "" {
		return nil
	}
	return service.options.BotMachine(botID)
}
