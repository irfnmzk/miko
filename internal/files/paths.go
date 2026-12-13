package files

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrOutsideRoot = errors.New("path is outside the session folder")
	ErrNotFound    = errors.New("file not found")
)

func resolve(root string, relative string) (string, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	cleaned := filepath.Clean(filepath.FromSlash(strings.TrimPrefix(relative, "/")))
	if cleaned == "." {
		return realRoot, nil
	}
	if filepath.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", ErrOutsideRoot
	}
	target, err := filepath.EvalSymlinks(filepath.Join(realRoot, cleaned))
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !isInside(realRoot, target) {
		return "", ErrOutsideRoot
	}
	return target, nil
}

func isInside(root string, target string) bool {
	if target == root {
		return true
	}
	relative, err := filepath.Rel(root, target)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func relativeTo(root string, target string) string {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	relative, err := filepath.Rel(realRoot, target)
	if err != nil {
		return target
	}
	return filepath.ToSlash(relative)
}
