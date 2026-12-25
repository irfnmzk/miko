package cloud

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	hasChat     = `cd "$HOME/.kiro" 2>/dev/null && compgen -G "sessions/*/$1/session.json" || true`
	saveChat    = `cd "$HOME/.kiro" && tar --create --gzip --file - sessions/*/"$1"`
	restoreChat = `mkdir -p "$HOME/.kiro" && tar --extract --gzip --file - --directory "$HOME/.kiro"`
)

var chatIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

var errBadChatID = errors.New("unexpected kiro chat id")

func (running *Running) HasChat(ctx context.Context, chatID string) (bool, error) {
	if !chatIDPattern.MatchString(chatID) {
		return false, errBadChatID
	}
	found, err := running.docker.Run(ctx, nil, "exec", containerName, "bash", "-c", hasChat, "chat", chatID)
	if err != nil {
		return false, fmt.Errorf("look for the chat in the sandbox: %w", err)
	}
	return strings.TrimSpace(string(found)) != "", nil
}

func (running *Running) SaveChat(ctx context.Context, chatID string) ([]byte, error) {
	if !chatIDPattern.MatchString(chatID) {
		return nil, errBadChatID
	}
	archive, err := running.docker.Run(ctx, nil, "exec", containerName, "bash", "-c", saveChat, "chat", chatID)
	if err != nil {
		return nil, fmt.Errorf("save the chat from the sandbox: %w", err)
	}
	return archive, nil
}

func (running *Running) RestoreChat(ctx context.Context, archive []byte) error {
	if _, err := running.docker.Run(ctx, bytes.NewReader(archive), "exec", "--interactive", containerName, "bash", "-c", restoreChat); err != nil {
		return fmt.Errorf("restore the chat in the sandbox: %w", err)
	}
	return nil
}
