package home

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

const (
	IgnoreFile   = ".mikoignore"
	MarkerFile   = ".miko-saved"
	ManifestName = ".miko-save-manifest"
)

var defaultIgnore = []string{".cache/", "node_modules/", ".venv/", "target/", "/" + MarkerFile, "/" + ManifestName}

type rule struct {
	pattern  *regexp.Regexp
	negated  bool
	onlyDirs bool
}

type Ignore struct {
	rules []rule
}

func NewIgnore(extra io.Reader) Ignore {
	lines := append([]string{}, defaultIgnore...)
	if extra != nil {
		scanner := bufio.NewScanner(extra)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}
	ignore := Ignore{}
	for _, line := range lines {
		if parsed, ok := parseRule(line); ok {
			ignore.rules = append(ignore.rules, parsed)
		}
	}
	return ignore
}

func parseRule(line string) (rule, bool) {
	line = strings.TrimRight(line, " \t\r")
	if line == "" || strings.HasPrefix(line, "#") {
		return rule{}, false
	}
	parsed := rule{}
	if strings.HasPrefix(line, "!") {
		parsed.negated = true
		line = line[1:]
	}
	if strings.HasSuffix(line, "/") {
		parsed.onlyDirs = true
		line = strings.TrimSuffix(line, "/")
	}
	if line == "" {
		return rule{}, false
	}
	anchored := strings.Contains(line, "/")
	line = strings.TrimPrefix(line, "/")
	expression := globToRegexp(line)
	if !anchored {
		expression = "(.*/)?" + expression
	}
	compiled, err := regexp.Compile("^" + expression + "$")
	if err != nil {
		return rule{}, false
	}
	parsed.pattern = compiled
	return parsed, true
}

func globToRegexp(glob string) string {
	var builder strings.Builder
	for index := 0; index < len(glob); index++ {
		character := glob[index]
		switch {
		case strings.HasPrefix(glob[index:], "**/"):
			builder.WriteString("(.*/)?")
			index += 2
		case strings.HasPrefix(glob[index:], "**"):
			builder.WriteString(".*")
			index++
		case character == '*':
			builder.WriteString("[^/]*")
		case character == '?':
			builder.WriteString("[^/]")
		default:
			builder.WriteString(regexp.QuoteMeta(string(character)))
		}
	}
	return builder.String()
}

func (ignore Ignore) Matches(path string, isDir bool) bool {
	ignored := false
	for _, each := range ignore.rules {
		if each.onlyDirs && !isDir {
			continue
		}
		if each.pattern.MatchString(path) {
			ignored = !each.negated
		}
	}
	return ignored
}
