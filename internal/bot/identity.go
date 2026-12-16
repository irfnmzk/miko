package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	identitySoul   = "soul"
	identityUser   = "user"
	identityMemory = "memory"
	sourceImported = "imported"
)

var identityFiles = map[string]string{
	identitySoul:   "SOUL.md",
	identityUser:   "USER.md",
	identityMemory: "MEMORY.md",
}

func (service *Service) identityText(ctx context.Context, botID string, kind string) string {
	service.importIdentity(ctx, botID)
	identity, _, err := service.options.Store.CurrentIdentity(ctx, botID, kind)
	if err != nil {
		log.Printf("read %s of bot %s: %v", kind, botID, err)
		return ""
	}
	return identity.Text
}

func (service *Service) saveIdentity(ctx context.Context, botID string, kind string, text string, source string) error {
	service.importIdentity(ctx, botID)
	_, err := service.options.Store.AddIdentity(ctx, botID, kind, text, source, service.options.Now())
	return err
}

func (service *Service) importIdentity(ctx context.Context, botID string) {
	service.importMutex.Lock()
	defer service.importMutex.Unlock()
	imported, err := service.options.Store.IdentityImported(ctx, botID)
	if err != nil || imported {
		return
	}
	if err := service.importIdentityFiles(ctx, botID); err != nil {
		if computer.IsOffline(err) {
			return
		}
		log.Printf("import soul, user and memory of bot %s: %v", botID, err)
		return
	}
	if err := service.options.Store.MarkIdentityImported(ctx, botID); err != nil {
		log.Print(err)
	}
}

func (service *Service) importIdentityFiles(ctx context.Context, botID string) error {
	for _, kind := range []string{identitySoul, identityUser, identityMemory} {
		if _, found, err := service.options.Store.CurrentIdentity(ctx, botID, kind); err != nil || found {
			if err != nil {
				return err
			}
			continue
		}
		text, err := service.readIdentityFile(ctx, botID, identityFiles[kind])
		if err != nil {
			return err
		}
		if strings.TrimSpace(text) == "" {
			continue
		}
		if _, err := service.options.Store.AddIdentity(ctx, botID, kind, text, sourceImported, service.options.Now()); err != nil {
			return err
		}
	}
	return nil
}

func (service *Service) readIdentityFile(ctx context.Context, botID string, name string) (string, error) {
	location := filepath.Join(service.homeOf(botID), name)
	if service.options.Machine == nil {
		content, err := os.ReadFile(location)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return string(content), err
	}
	content, err := service.options.Machine.ReadFile(ctx, location)
	if errors.Is(err, harness.ErrFileNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	return string(content), nil
}
