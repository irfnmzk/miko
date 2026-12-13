package session

import (
	"context"
	"errors"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var ErrFileConflict = errors.New("the file changed since it was opened")

type FileConflictError struct {
	Current api.FileContent
}

func (conflict *FileConflictError) Error() string {
	return ErrFileConflict.Error()
}

func (conflict *FileConflictError) Unwrap() error {
	return ErrFileConflict
}

func (service *Service) ListFiles(ctx context.Context, sessionID string, path string) (api.FileListing, error) {
	root, err := service.sessionFolder(ctx, sessionID)
	if err != nil {
		return api.FileListing{}, err
	}
	entries, err := files.List(root, path)
	if err != nil {
		return api.FileListing{}, fileProblem(err)
	}
	listing := api.FileListing{Path: path, Entries: make([]api.FileEntry, 0, len(entries))}
	for _, entry := range entries {
		listing.Entries = append(listing.Entries, api.FileEntry{Name: entry.Name, Path: entry.Path, IsDirectory: entry.IsDirectory, Size: entry.Size})
	}
	return listing, nil
}

func (service *Service) ReadFile(ctx context.Context, sessionID string, path string) (api.FileContent, error) {
	root, err := service.sessionFolder(ctx, sessionID)
	if err != nil {
		return api.FileContent{}, err
	}
	file, err := files.Read(root, path)
	if err != nil {
		return api.FileContent{}, fileProblem(err)
	}
	return toAPIFile(file), nil
}

func (service *Service) SaveFile(ctx context.Context, sessionID string, path string, request api.SaveFileRequest) (api.FileContent, error) {
	root, err := service.sessionFolder(ctx, sessionID)
	if err != nil {
		return api.FileContent{}, err
	}
	file, err := files.Write(root, path, request.Content, request.BaseRevision)
	if errors.Is(err, files.ErrConflict) {
		return api.FileContent{}, &FileConflictError{Current: toAPIFile(file)}
	}
	if err != nil {
		return api.FileContent{}, fileProblem(err)
	}
	return toAPIFile(file), nil
}

func (service *Service) FileIndex(ctx context.Context, sessionID string) (api.FileIndex, error) {
	root, err := service.sessionFolder(ctx, sessionID)
	if err != nil {
		return api.FileIndex{}, err
	}
	paths, err := files.Index(ctx, root)
	if err != nil {
		return api.FileIndex{}, err
	}
	if paths == nil {
		paths = []string{}
	}
	return api.FileIndex{Paths: paths}, nil
}

func (service *Service) sessionFolder(ctx context.Context, sessionID string) (string, error) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return "", err
	}
	return record.Cwd, nil
}

func fileProblem(err error) error {
	switch {
	case errors.Is(err, files.ErrNotFound):
		return store.ErrNotFound
	case errors.Is(err, files.ErrOutsideRoot):
		return problem.New("That path is outside the session folder.")
	case errors.Is(err, files.ErrIsDirectory):
		return problem.New("That path is a folder, not a file.")
	case errors.Is(err, files.ErrNotEditable):
		return problem.New("This file is too large or not text, so it cannot be edited here.")
	}
	return err
}

func toAPIFile(file files.File) api.FileContent {
	return api.FileContent{Path: file.Path, Content: file.Content, Revision: file.Revision, Size: file.Size, Editable: file.Editable}
}
