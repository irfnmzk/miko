package home

import (
	"regexp"
	"strings"
)

type rule struct {
	pattern  *regexp.Regexp
	negated  bool
	onlyDirs bool
}

func parseRules(lines []string) []rule {
	rules := []rule{}
	for _, line := range lines {
		if parsed, ok := parseRule(line); ok {
			rules = append(rules, parsed)
		}
	}
	return rules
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
		case character == '[' && classEnd(glob, index) > 0:
			end := classEnd(glob, index)
			builder.WriteString(classToRegexp(glob[index+1 : end]))
			index = end
		case character == '\\' && index+1 < len(glob):
			index++
			builder.WriteString(regexp.QuoteMeta(glob[index : index+1]))
		default:
			builder.WriteString(regexp.QuoteMeta(glob[index : index+1]))
		}
	}
	return builder.String()
}

func classEnd(glob string, start int) int {
	if start+2 >= len(glob) {
		return -1
	}
	length := strings.IndexByte(glob[start+2:], ']')
	if length < 0 {
		return -1
	}
	return start + 2 + length
}

func classToRegexp(class string) string {
	class = strings.NewReplacer(`\`, `\\`, `[`, `\[`).Replace(class)
	if strings.HasPrefix(class, "!") {
		class = "^" + class[1:]
	}
	return "[" + class + "]"
}
