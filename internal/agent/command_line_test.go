package agent

import (
	"slices"
	"strings"
	"testing"
)

func quote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func TestTheServersQuotedCommandIsReadBackWordForWord(t *testing.T) {
	words := []string{"sudo", "--non-interactive", "env", "HOME=/home/miko", "bash", "-lc", "echo 'hi' && rm -rf \"$HOME\"; ls", ""}
	quoted := []string{}
	for _, word := range words {
		quoted = append(quoted, quote(word))
	}

	got, err := parseCommandLine(strings.Join(quoted, " "))

	if err != nil || !slices.Equal(got, words) {
		t.Fatalf("expected %q, got %q, %v", words, got, err)
	}
}

func TestOnlyQuotedWordsAreAccepted(t *testing.T) {
	for _, line := range []string{"docker ps", "'docker' ps", "'docker'; rm -rf /", "'docker' 'ps", "", "'docker''ps'"} {
		if _, err := parseCommandLine(line); err == nil {
			t.Fatalf("expected %q to be refused", line)
		}
	}
}
