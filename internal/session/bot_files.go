package session

import (
	"context"
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type BotFile struct {
	Name    string
	Content []byte
}

type WorkFolder func(ctx context.Context, record store.Session) string

func (service *Service) SetWorkFolder(folder WorkFolder) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.workFolder = folder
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
	for _, folder := range service.fileFolders(ctx, record) {
		content, err := machine.ReadFile(ctx, filepath.Join(folder, filepath.FromSlash(clean)))
		if errors.Is(err, harness.ErrFileNotFound) {
			continue
		}
		if err != nil {
			return BotFile{}, true, err
		}
		return BotFile{Name: path.Base(clean), Content: content}, true, nil
	}
	return BotFile{}, true, files.ErrNotFound
}

func (service *Service) fileFolders(ctx context.Context, record store.Session) []string {
	service.turns.Lock()
	folder := service.workFolder
	service.turns.Unlock()
	if folder == nil {
		return []string{record.Cwd}
	}
	if work := folder(ctx, record); work != "" {
		return []string{work, record.Cwd}
	}
	return []string{record.Cwd}
}

func (service *Service) botMachine(botID string) harness.Machine {
	if service.options.BotMachine == nil || botID == "" {
		return nil
	}
	return service.options.BotMachine(botID)
}
