package home

import (
	"io/fs"
	"os"
	"path/filepath"
)

func Scan(root string) (Manifest, error) {
	ignore := NewIgnore(nil)
	if file, err := os.Open(filepath.Join(root, IgnoreFile)); err == nil {
		ignore = NewIgnore(file)
		file.Close()
	}
	manifest := Manifest{}
	err := filepath.WalkDir(root, func(full string, entry fs.DirEntry, err error) error {
		if err != nil {
			return skipUnreadable(full, root, entry)
		}
		relative, _ := filepath.Rel(root, full)
		if relative == "." {
			return nil
		}
		relative = filepath.ToSlash(relative)
		if ignore.Matches(relative, entry.IsDir()) {
			return skipIgnored(entry)
		}
		if entry.IsDir() {
			return nil
		}
		if found, ok := scanned(full, relative, entry); ok {
			manifest[relative] = found
		}
		return nil
	})
	return manifest, err
}

func skipUnreadable(full string, root string, entry fs.DirEntry) error {
	if full == root {
		return fs.ErrNotExist
	}
	if entry != nil && entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func skipIgnored(entry fs.DirEntry) error {
	if entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func scanned(full string, relative string, entry fs.DirEntry) (Entry, bool) {
	info, err := entry.Info()
	if err != nil {
		return Entry{}, false
	}
	found := Entry{Path: relative, ModTime: info.ModTime().UnixNano(), Mode: uint32(info.Mode().Perm())}
	switch {
	case info.Mode().IsRegular():
		found.Size = info.Size()
		return found, true
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(full)
		if err != nil {
			return Entry{}, false
		}
		found.Link = target
		return found, true
	}
	return Entry{}, false
}
