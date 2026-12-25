package home

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	AllowlistFile = ".mikosync"
	MarkerFile    = ".miko-saved"
	ManifestName  = ".miko-save-manifest"
)

func isAlwaysSaved(topLevel string) bool {
	switch topLevel {
	case "skills", "repos", "worktrees", "pages", ".miko-history", AllowlistFile:
		return true
	}
	return false
}

func isMikoFile(topLevel string) bool {
	return topLevel == MarkerFile || topLevel == ManifestName
}

func isBuildOrCacheFolder(name string) bool {
	switch name {
	case "node_modules", ".cache", ".venv", "target":
		return true
	}
	return false
}

type allowlist struct {
	rules      []rule
	exactPaths []string
}

func readAllowlist(root string) allowlist {
	file, err := os.Open(filepath.Join(root, AllowlistFile))
	if err != nil {
		return allowlist{}
	}
	defer file.Close()
	return parseAllowlist(file)
}

func parseAllowlist(input io.Reader) allowlist {
	lines := []string{}
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	list := allowlist{rules: parseRules(lines)}
	for _, line := range lines {
		if exact, ok := exactPath(line); ok {
			list.exactPaths = append(list.exactPaths, exact)
		}
	}
	return list
}

func exactPath(line string) (string, bool) {
	line = strings.TrimRight(line, " \t\r")
	if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") || strings.ContainsAny(line, `*?[\`) {
		return "", false
	}
	line = strings.TrimPrefix(line, "/")
	return line, ValidPath(line) && !isMikoFile(line)
}

func (list allowlist) listsAnything() bool {
	return slices.ContainsFunc(list.rules, func(each rule) bool { return !each.negated })
}

func (list allowlist) lists(path string, isDir bool, parentListed bool) bool {
	listed := parentListed
	for _, each := range list.rules {
		if each.onlyDirs && !isDir {
			continue
		}
		if each.pattern.MatchString(path) {
			listed = !each.negated
		}
	}
	return listed
}
