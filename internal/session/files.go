package session

import (
	"context"
	"errors"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) Folder(ctx context.Context, sessionID string) (string, error) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return "", err
	}
	return record.Cwd, nil
}

func FileProblem(err error) error {
	switch {
	case errors.Is(err, files.ErrNotFound):
		return store.ErrNotFound
	case errors.Is(err, files.ErrOutsideRoot):
		return problem.New("That path is outside the session folder.")
	case errors.Is(err, files.ErrIsDirectory):
		return problem.New("That path is a folder, not a file.")
	}
	return err
}
