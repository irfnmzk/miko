package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"path"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/problem"
)

func (service *Service) attachBotFiles(ctx context.Context, sessionID string, botID string, paths []string) ([]api.Attachment, error) {
	attachments := []api.Attachment{}
	for _, filePath := range paths {
		attachment, err := service.attachBotFile(ctx, sessionID, botID, filePath)
		if err != nil {
			return nil, err
		}
		attachments = append(attachments, attachment)
	}
	return attachments, nil
}

func (service *Service) attachBotFile(ctx context.Context, sessionID string, botID string, filePath string) (api.Attachment, error) {
	machine := service.botMachine(botID)
	if machine == nil {
		return api.Attachment{}, problem.New("Files can't be attached here.")
	}
	location, err := service.messageFilePath(ctx, sessionID, botID, filePath)
	if errors.Is(err, files.ErrOutsideRoot) {
		return api.Attachment{}, problem.New(fmt.Sprintf("%s is outside /home/miko on your computer; copy it into your home first.", filePath))
	}
	if err != nil {
		return api.Attachment{}, err
	}
	file, err := readSmallFile(ctx, machine, location)
	if err != nil {
		return api.Attachment{}, botFileProblem(filePath, err)
	}
	return service.UploadAttachment(file.Name, mime.TypeByExtension(path.Ext(file.Name)), bytes.NewReader(file.Content))
}

func botFileProblem(filePath string, err error) error {
	switch {
	case errors.Is(err, files.ErrNotFound):
		return problem.New(fmt.Sprintf("%s was not found on your computer.", filePath))
	case errors.Is(err, ErrMessageFileTooLarge):
		return problem.New(fmt.Sprintf("%s is larger than 25 MB; share a smaller file or a link.", filePath))
	}
	if message, known := problem.Message(err); known {
		return problem.New(fmt.Sprintf("Could not attach %s: %s", filePath, message))
	}
	return fmt.Errorf("attach %s: %w", filePath, err)
}
