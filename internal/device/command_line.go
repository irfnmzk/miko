package device

import (
	"errors"
	"strings"
)

var (
	errNotQuoted      = errors.New("every word must be single-quoted")
	errNotAContainer  = errors.New("only docker and podman commands are allowed")
	allowedContainers = map[string]bool{"docker": true, "podman": true}
)

func parseCommandLine(line string) ([]string, error) {
	words := []string{}
	rest := line
	for rest != "" {
		word, remaining, err := readQuotedWord(rest)
		if err != nil {
			return nil, err
		}
		words = append(words, word)
		rest = strings.TrimPrefix(remaining, " ")
		if remaining != "" && !strings.HasPrefix(remaining, " ") {
			return nil, errNotQuoted
		}
	}
	if len(words) == 0 {
		return nil, errNotQuoted
	}
	return words, nil
}

func readQuotedWord(text string) (string, string, error) {
	var word strings.Builder
	rest := text
	for {
		if !strings.HasPrefix(rest, "'") {
			return "", "", errNotQuoted
		}
		end := strings.Index(rest[1:], "'")
		if end == -1 {
			return "", "", errNotQuoted
		}
		word.WriteString(rest[1 : end+1])
		rest = rest[end+2:]
		escaped, found := strings.CutPrefix(rest, `\'`)
		if !found {
			return word.String(), rest, nil
		}
		word.WriteString("'")
		rest = escaped
	}
}

func containerCommand(line string, runtime string) ([]string, error) {
	words, err := parseCommandLine(line)
	if err != nil {
		return nil, err
	}
	if !allowedContainers[words[0]] {
		return nil, errNotAContainer
	}
	return append([]string{runtime}, words[1:]...), nil
}
