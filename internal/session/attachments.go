package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
)

const (
	maxAttachments      = 10
	maxAttachmentBytes  = 1 << 30
	maxInlineImageBytes = 10 << 20
)

var attachmentIDPattern = regexp.MustCompile(`^[0-9a-f]{24}$`)

var inlineImageTypes = map[string]bool{
	"image/gif":  true,
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

type messagePayload struct {
	Attachments []api.Attachment   `json:"attachments,omitempty"`
	Routine     string             `json:"routine,omitempty"`
	Watcher     string             `json:"watcher,omitempty"`
	Thread      *api.ThreadMention `json:"thread,omitempty"`
	BotID       string             `json:"botId,omitempty"`
	MemberID    string             `json:"memberId,omitempty"`
	Files       []string           `json:"files,omitempty"`
	Steered     bool               `json:"steered,omitempty"`
	Aside       bool               `json:"aside,omitempty"`
}

type AttachmentFile struct {
	Path       string
	Attachment api.Attachment
	Described  bool
}

func (service *Service) UploadAttachment(name string, mimeType string, content io.Reader) (api.Attachment, error) {
	attachment := api.Attachment{ID: newID(), Name: attachmentName(name), MimeType: attachmentMimeType(mimeType)}
	folder := filepath.Join(service.options.AttachmentsRoot, attachment.ID)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return api.Attachment{}, fmt.Errorf("create attachment folder: %w", err)
	}
	size, err := writeAttachmentContent(filepath.Join(folder, attachment.Name), content)
	if err != nil {
		os.RemoveAll(folder)
		return api.Attachment{}, err
	}
	attachment.Size = int(size)
	if err := service.writeAttachmentDescription(attachment); err != nil {
		os.RemoveAll(folder)
		return api.Attachment{}, err
	}
	return attachment, nil
}

func writeAttachmentContent(path string, content io.Reader) (int64, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, fmt.Errorf("create attachment: %w", err)
	}
	defer file.Close()
	size, err := io.Copy(file, io.LimitReader(content, maxAttachmentBytes+1))
	if err != nil {
		return 0, fmt.Errorf("save attachment: %w", err)
	}
	if size > maxAttachmentBytes {
		return 0, problem.New("Files can be up to 1 GB.")
	}
	if size == 0 {
		return 0, problem.New("The file is empty.")
	}
	return size, nil
}

func (service *Service) writeAttachmentDescription(attachment api.Attachment) error {
	description, err := json.Marshal(attachment)
	if err != nil {
		return fmt.Errorf("encode attachment: %w", err)
	}
	if err := os.WriteFile(service.attachmentDescriptionPath(attachment.ID), description, 0o600); err != nil {
		return fmt.Errorf("save attachment description: %w", err)
	}
	return nil
}

func (service *Service) attachmentDescriptionPath(id string) string {
	return filepath.Join(service.options.AttachmentsRoot, id+".json")
}

func attachmentName(name string) string {
	printable := strings.Map(func(character rune) rune {
		if character < 0x20 || character == 0x7f {
			return -1
		}
		return character
	}, strings.ReplaceAll(name, "\\", "/"))
	base := filepath.Base(filepath.Clean("/" + printable))
	if base == "/" || base == "." {
		return "file"
	}
	return base
}

func attachmentMimeType(mimeType string) string {
	clean, _, _ := strings.Cut(mimeType, ";")
	clean = strings.ToLower(strings.TrimSpace(clean))
	if clean == "" {
		return "application/octet-stream"
	}
	return clean
}

func (service *Service) uploadedAttachments(ids []string) ([]api.Attachment, error) {
	if len(ids) > maxAttachments {
		return nil, problem.New(fmt.Sprintf("Attach at most %d files to one message.", maxAttachments))
	}
	attachments := make([]api.Attachment, 0, len(ids))
	for _, id := range ids {
		file, err := service.AttachmentFile(id)
		if err != nil {
			return nil, err
		}
		if !file.Described {
			return nil, problem.New("An attached file is no longer available. Attach it again.")
		}
		attachments = append(attachments, file.Attachment)
	}
	return attachments, nil
}

func (service *Service) AttachmentFile(id string) (AttachmentFile, error) {
	if !attachmentIDPattern.MatchString(id) {
		return AttachmentFile{}, problem.New("Unknown attachment.")
	}
	description, err := os.ReadFile(service.attachmentDescriptionPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return AttachmentFile{Path: filepath.Join(service.options.AttachmentsRoot, id)}, nil
	}
	if err != nil {
		return AttachmentFile{}, fmt.Errorf("read attachment description: %w", err)
	}
	var attachment api.Attachment
	if err := json.Unmarshal(description, &attachment); err != nil {
		return AttachmentFile{}, fmt.Errorf("decode attachment description: %w", err)
	}
	path := filepath.Join(service.options.AttachmentsRoot, id, attachmentName(attachment.Name))
	return AttachmentFile{Path: path, Attachment: attachment, Described: true}, nil
}

func (file AttachmentFile) ShowsInline() bool {
	return !file.Described || inlineImageTypes[file.Attachment.MimeType]
}
