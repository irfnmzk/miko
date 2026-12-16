package fleet

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/agent/home"
)

func (service *Service) readSavedList(botID string) (home.Manifest, error) {
	file, err := os.Open(service.savedListPath(botID))
	if errors.Is(err, fs.ErrNotExist) {
		return home.Manifest{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the saved list: %w", err)
	}
	defer file.Close()
	return home.ReadManifest(file)
}

func (service *Service) writeSavedList(botID string, manifest home.Manifest) error {
	target := service.savedListPath(botID)
	temporary, err := os.CreateTemp(filepath.Dir(target), ".saved-list-*")
	if err != nil {
		return fmt.Errorf("write the saved list: %w", err)
	}
	writeErr := home.WriteManifest(temporary, manifest)
	closeErr := temporary.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		os.Remove(temporary.Name())
		return fmt.Errorf("write the saved list: %w", err)
	}
	if err := os.Rename(temporary.Name(), target); err != nil {
		os.Remove(temporary.Name())
		return fmt.Errorf("write the saved list: %w", err)
	}
	return nil
}
