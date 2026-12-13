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

func (service *Service) ReadBotFile(ctx context.Context, sessionID string, relativePath string) (BotFile, bool, error) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return BotFile{}, false, err
	}
	if record.Location != LocationBot || service.options.BotMachine == nil {
		return BotFile{}, false, nil
	}
	clean := strings.TrimPrefix(path.Clean("/"+relativePath), "/")
	if clean == "" {
		return BotFile{}, true, files.ErrNotFound
	}
	content, err := service.options.BotMachine.ReadFile(ctx, filepath.Join(record.Cwd, filepath.FromSlash(clean)))
	if errors.Is(err, harness.ErrFileNotFound) {
		return BotFile{}, true, files.ErrNotFound
	}
	if err != nil {
		return BotFile{}, true, err
	}
	return BotFile{Name: path.Base(clean), Content: content}, true, nil
}
