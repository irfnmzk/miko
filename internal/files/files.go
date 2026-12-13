package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/git"
)

const (
	maxEditableBytes = 1 << 20
	maxListedEntries = 5000
	maxIndexedPaths  = 50000
	binarySniffBytes = 8000
)

var (
	ErrConflict    = errors.New("the file changed since it was opened")
	ErrNotEditable = errors.New("this file is too large or not text, so it cannot be edited")
	ErrIsDirectory = errors.New("path is a folder")
)

var skippedFolders = map[string]bool{".git": true, "node_modules": true}

type Entry struct {
	Name        string
	Path        string
	IsDirectory bool
	Size        int64
}

type File struct {
	Path     string
	Content  string
	Revision string
	Size     int64
	Editable bool
}

func List(root string, relative string) ([]Entry, error) {
	directory, err := resolve(root, relative)
	if err != nil {
		return nil, err
	}
	dirEntries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", relative, err)
	}
	entries := make([]Entry, 0, len(dirEntries))
	for _, dirEntry := range dirEntries {
		if dirEntry.Name() == ".git" || len(entries) >= maxListedEntries {
			continue
		}
		entry, ok := describe(directory, dirEntry)
		if ok {
			entry.Path = path.Join(relativeTo(root, directory), entry.Name)
			entries = append(entries, entry)
		}
	}
	sort.Slice(entries, func(left, right int) bool {
		if entries[left].IsDirectory != entries[right].IsDirectory {
			return entries[left].IsDirectory
		}
		return strings.ToLower(entries[left].Name) < strings.ToLower(entries[right].Name)
	})
	return entries, nil
}

func describe(directory string, dirEntry fs.DirEntry) (Entry, bool) {
	info, err := os.Stat(filepath.Join(directory, dirEntry.Name()))
	if err != nil {
		return Entry{}, false
	}
	return Entry{Name: dirEntry.Name(), IsDirectory: info.IsDir(), Size: info.Size()}, true
}

func Read(root string, relative string) (File, error) {
	target, err := resolve(root, relative)
	if err != nil {
		return File{}, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return File{}, err
	}
	if info.IsDir() {
		return File{}, ErrIsDirectory
	}
	file := File{Path: relativeTo(root, target), Size: info.Size()}
	if info.Size() > maxEditableBytes {
		return file, nil
	}
	content, err := os.ReadFile(target)
	if err != nil {
		return File{}, err
	}
	file.Revision = revisionOf(content)
	if isText(content) {
		file.Content = string(content)
		file.Editable = true
	}
	return file, nil
}

func Write(root string, relative string, content string, baseRevision string) (File, error) {
	current, err := Read(root, relative)
	if err != nil {
		return File{}, err
	}
	if !current.Editable {
		return File{}, ErrNotEditable
	}
	if current.Revision != baseRevision {
		return current, ErrConflict
	}
	target, err := resolve(root, relative)
	if err != nil {
		return File{}, err
	}
	if err := replaceContents(target, []byte(content)); err != nil {
		return File{}, err
	}
	return Read(root, relative)
}

func replaceContents(target string, content []byte) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".miko-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(content); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Chmod(temporary.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), target)
}

func Index(ctx context.Context, root string) ([]string, error) {
	if git.IsRepository(ctx, root) {
		if paths, err := git.ListFiles(ctx, root); err == nil {
			return limit(paths), nil
		}
	}
	return walk(root)
}

func walk(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && skippedFolders[entry.Name()] {
			return filepath.SkipDir
		}
		if len(paths) >= maxIndexedPaths {
			return filepath.SkipAll
		}
		if !entry.IsDir() {
			relative, _ := filepath.Rel(root, current)
			paths = append(paths, filepath.ToSlash(relative))
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

func limit(paths []string) []string {
	if len(paths) > maxIndexedPaths {
		return paths[:maxIndexedPaths]
	}
	return paths
}

func revisionOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:12])
}

func isText(content []byte) bool {
	sniff := content
	if len(sniff) > binarySniffBytes {
		sniff = sniff[:binarySniffBytes]
	}
	return !bytes.Contains(sniff, []byte{0}) && utf8.Valid(content)
}

func Open(root string, relative string) (*os.File, fs.FileInfo, error) {
	target, err := resolve(root, relative)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if info.IsDir() {
		file.Close()
		return nil, nil, ErrIsDirectory
	}
	return file, info, nil
}
