package home

import (
	"context"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const gitTimeout = 2 * time.Minute

type repository struct {
	root    string
	folder  string
	loaded  bool
	failed  bool
	ignored map[string]bool
}

func (repo *repository) ignores(name string) bool {
	repo.load()
	for name != repo.folder && name != "." {
		if repo.ignored[name] || (repo.failed && isBuildOrCacheFolder(path.Base(name))) {
			return true
		}
		name = path.Dir(name)
	}
	return false
}

func (repo *repository) load() {
	if repo.loaded {
		return
	}
	repo.loaded = true
	ignored, err := ignoredByGit(filepath.Join(repo.root, filepath.FromSlash(repo.folder)))
	if err != nil {
		repo.failed = true
		return
	}
	repo.ignored = map[string]bool{}
	for _, each := range ignored {
		repo.ignored[path.Join(repo.folder, each)] = true
	}
}

func ignoredByGit(folder string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", "-C", folder, "-c", "core.fsmonitor=false", "-c", "core.excludesFile=/dev/null",
		"ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	output, err := command.Output()
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(string(output), func(character rune) bool { return character == 0 }), nil
}

func isWorkingCopy(folder string) bool {
	_, err := os.Lstat(filepath.Join(folder, ".git"))
	return err == nil
}

func isBareRepository(folder string) bool {
	head, err := os.Stat(filepath.Join(folder, "HEAD"))
	return err == nil && head.Mode().IsRegular() && isFolder(filepath.Join(folder, "objects")) && isFolder(filepath.Join(folder, "refs"))
}

func isFolder(folder string) bool {
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}
