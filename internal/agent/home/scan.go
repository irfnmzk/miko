package home

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

type scanning struct {
	root     string
	list     allowlist
	manifest Manifest
}

type place struct {
	path       string
	kept       bool
	alwaysKept bool
	gitData    bool
	repository *repository
}

func Scan(root string) (Manifest, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	scan := &scanning{root: root, list: readAllowlist(root), manifest: Manifest{}}
	for _, entry := range entries {
		if !isMikoFile(entry.Name()) {
			always := isAlwaysSaved(entry.Name())
			scan.visit(place{kept: always, alwaysKept: always}, entry)
		}
	}
	for _, each := range scan.list.exactPaths {
		scan.addExact(each)
	}
	return scan.manifest, nil
}

func (scan *scanning) visit(parent place, entry fs.DirEntry) {
	name := path.Join(parent.path, entry.Name())
	if parent.repository == nil && !parent.gitData && entry.IsDir() && isBuildOrCacheFolder(entry.Name()) {
		return
	}
	kept := parent.alwaysKept || scan.list.lists(name, entry.IsDir(), parent.kept)
	if kept && parent.repository != nil && !parent.gitData && parent.repository.ignores(name) {
		return
	}
	if entry.IsDir() {
		here := parent
		here.path, here.kept = name, kept
		scan.enter(here)
		return
	}
	if kept {
		scan.add(name, entry)
	}
}

func (scan *scanning) enter(here place) {
	if !here.kept && !scan.list.listsAnything() {
		return
	}
	full := scan.full(here.path)
	if !here.gitData {
		switch {
		case here.repository != nil && path.Base(here.path) == ".git", isBareRepository(full):
			here.gitData = true
		case isWorkingCopy(full):
			here.repository = &repository{root: scan.root, folder: here.path}
		}
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return
	}
	for _, entry := range entries {
		scan.visit(here, entry)
	}
}

func (scan *scanning) addExact(name string) {
	for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
		info, err := os.Lstat(scan.full(parent))
		if err != nil || !info.IsDir() {
			return
		}
	}
	if info, err := os.Lstat(scan.full(name)); err == nil {
		scan.add(name, fs.FileInfoToDirEntry(info))
	}
}

func (scan *scanning) add(name string, entry fs.DirEntry) {
	if found, ok := scanned(scan.full(name), name, entry); ok {
		scan.manifest[name] = found
	}
}

func (scan *scanning) full(name string) string {
	return filepath.Join(scan.root, filepath.FromSlash(name))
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
