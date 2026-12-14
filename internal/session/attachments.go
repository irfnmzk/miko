package session

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
)

const (
	maxAttachments     = 10
	maxAttachmentBytes = 10 << 20
)

var attachmentIDPattern = regexp.MustCompile(`^[0-9a-f]{24}$`)

type messagePayload struct {
	Attachments []api.Attachment `json:"attachments,omitempty"`
	Routine     string           `json:"routine,omitempty"`
}

func (service *Service) saveAttachments(incoming []api.NewAttachment) ([]api.Attachment, []harness.Image, error) {
	if len(incoming) > maxAttachments {
		return nil, nil, problem.New(fmt.Sprintf("Attach at most %d images to one message.", maxAttachments))
	}
	attachments := []api.Attachment{}
	images := []harness.Image{}
	for _, attachment := range incoming {
		if !strings.HasPrefix(attachment.MimeType, "image/") {
			return nil, nil, problem.New("Only images can be attached.")
		}
		data, err := base64.StdEncoding.DecodeString(attachment.Data)
		if err != nil {
			return nil, nil, problem.New("An attachment could not be read.")
		}
		if len(data) > maxAttachmentBytes {
			return nil, nil, problem.New(attachment.Name + " is larger than 10 MB.")
		}
		saved := api.Attachment{ID: newID(), Name: filepath.Base(attachment.Name), MimeType: attachment.MimeType, Size: len(data)}
		if err := os.MkdirAll(service.options.AttachmentsRoot, 0o700); err != nil {
			return nil, nil, err
		}
		if err := os.WriteFile(filepath.Join(service.options.AttachmentsRoot, saved.ID), data, 0o600); err != nil {
			return nil, nil, err
		}
		attachments = append(attachments, saved)
		images = append(images, harness.Image{MimeType: attachment.MimeType, Data: data})
	}
	return attachments, images, nil
}

func (service *Service) AttachmentPath(id string) (string, error) {
	if !attachmentIDPattern.MatchString(id) {
		return "", problem.New("Unknown attachment.")
	}
	return filepath.Join(service.options.AttachmentsRoot, id), nil
}
