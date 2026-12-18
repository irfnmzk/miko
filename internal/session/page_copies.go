package session

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const pageCopyTimeout = 2 * time.Minute

var pageFileLine = regexp.MustCompile(`(?m)^::miko-page\{file="([^"]+)"`)

func pageFilesIn(text string) []string {
	if !strings.Contains(text, "::miko-page{") {
		return nil
	}
	found := []string{}
	for _, match := range pageFileLine.FindAllStringSubmatch(text, -1) {
		if clean := cleanPagePath(match[1]); clean != "" {
			found = append(found, clean)
		}
	}
	return found
}

func cleanPagePath(file string) string {
	if path.IsAbs(file) || filepath.IsAbs(file) {
		return ""
	}
	return strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(file)), "/")
}

func (service *Service) pageCopyPath(sessionID string, clean string) string {
	return filepath.Join(service.options.PagesRoot, sessionID, filepath.FromSlash(clean))
}

func (service *Service) keepPagesOf(sessionID string, replies []store.Item) {
	if service.options.PagesRoot == "" {
		return
	}
	files := []string{}
	for _, reply := range replies {
		files = append(files, pageFilesIn(reply.Text)...)
	}
	if len(files) == 0 {
		return
	}
	go service.copyPages(sessionID, files)
}

func (service *Service) copyPages(sessionID string, files []string) {
	ctx, cancel := context.WithTimeout(context.Background(), pageCopyTimeout)
	defer cancel()
	for _, clean := range files {
		page, live, err := service.readLiveBotFile(ctx, sessionID, clean)
		if err != nil || !live || len(page.Content) > MaxMessageFileBytes {
			continue
		}
		service.savePageCopy(sessionID, clean, page.Content)
	}
}

func (service *Service) savePageCopy(sessionID string, clean string, content []byte) error {
	target := service.pageCopyPath(sessionID, clean)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("make the page copy folder: %w", err)
	}
	if err := os.WriteFile(target+".new", content, 0o600); err != nil {
		return fmt.Errorf("copy page %s: %w", clean, err)
	}
	return os.Rename(target+".new", target)
}

func (service *Service) pageCopy(sessionID string, clean string) (BotFile, bool) {
	if service.options.PagesRoot == "" || clean == "" {
		return BotFile{}, false
	}
	content, err := os.ReadFile(service.pageCopyPath(sessionID, clean))
	if err != nil {
		return BotFile{}, false
	}
	return BotFile{Name: path.Base(clean), Content: content}, true
}
