package session

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const attachmentCopyTimeout = 15 * time.Minute

type turnMessage struct {
	Text        string
	Attachments []api.Attachment
}

func (service *Service) promptFor(ctx context.Context, record store.Session, message turnMessage) (harness.Prompt, error) {
	prompt := harness.Prompt{Text: message.Text}
	if len(message.Attachments) == 0 {
		return prompt, nil
	}
	var lines []string
	for _, attachment := range message.Attachments {
		file, err := service.AttachmentFile(attachment.ID)
		if err != nil {
			return harness.Prompt{}, err
		}
		location, err := service.placeAttachment(ctx, record, file)
		if err != nil {
			return harness.Prompt{}, err
		}
		lines = append(lines, fmt.Sprintf("- %s (%s, %s)", location, attachment.MimeType, formatSize(attachment.Size)))
		image, inline, err := inlineImage(file)
		if err != nil {
			return harness.Prompt{}, err
		}
		if inline {
			prompt.Images = append(prompt.Images, image)
		}
	}
	prompt.Text = strings.TrimSpace(message.Text + "\n\nAttached files:\n" + strings.Join(lines, "\n"))
	return prompt, nil
}

func (service *Service) placeAttachment(ctx context.Context, record store.Session, file AttachmentFile) (string, error) {
	if record.Location != LocationBot || service.options.BotMachine == nil {
		return file.Path, nil
	}
	relative := path.Join("attachments", file.Attachment.ID, file.Attachment.Name)
	source, err := os.Open(file.Path)
	if err != nil {
		return "", fmt.Errorf("open attachment %s: %w", file.Attachment.Name, err)
	}
	defer source.Close()
	ctx, cancel := context.WithTimeout(ctx, attachmentCopyTimeout)
	defer cancel()
	destination := filepath.Join(record.Cwd, filepath.FromSlash(relative))
	if err := service.options.BotMachine.WriteFile(ctx, destination, source); err != nil {
		return "", fmt.Errorf("copy %s to the computer: %w", file.Attachment.Name, err)
	}
	return relative, nil
}

func inlineImage(file AttachmentFile) (harness.Image, bool, error) {
	attachment := file.Attachment
	if !inlineImageTypes[attachment.MimeType] || attachment.Size > maxInlineImageBytes {
		return harness.Image{}, false, nil
	}
	data, err := os.ReadFile(file.Path)
	if err != nil {
		return harness.Image{}, false, fmt.Errorf("read image %s: %w", attachment.Name, err)
	}
	return harness.Image{MimeType: attachment.MimeType, Data: data}, true, nil
}

func formatSize(bytes int) string {
	const unit = 1024
	switch {
	case bytes < unit:
		return fmt.Sprintf("%d bytes", bytes)
	case bytes < unit*unit:
		return fmt.Sprintf("%.1f KB", float64(bytes)/unit)
	case bytes < unit*unit*unit:
		return fmt.Sprintf("%.1f MB", float64(bytes)/(unit*unit))
	default:
		return fmt.Sprintf("%.1f GB", float64(bytes)/(unit*unit*unit))
	}
}

func attachmentNote(payload string) string {
	var decoded messagePayload
	if payload == "" || json.Unmarshal([]byte(payload), &decoded) != nil || len(decoded.Attachments) == 0 {
		return ""
	}
	names := make([]string, 0, len(decoded.Attachments))
	for _, attachment := range decoded.Attachments {
		names = append(names, attachment.Name)
	}
	return "[attached: " + strings.Join(names, ", ") + "]"
}
