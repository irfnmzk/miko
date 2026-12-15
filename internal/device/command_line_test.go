package device

import (
	"slices"
	"strings"
	"testing"
)

func quote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func TestTheServersQuotedCommandIsReadBackWordForWord(t *testing.T) {
	words := []string{"docker", "exec", "-u", "miko", "box", "bash", "-lc", "echo 'hi' && rm -rf \"$HOME\"; ls", ""}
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

func TestOnlyContainerCommandsRunAndUseThisMachinesRuntime(t *testing.T) {
	got, err := containerCommand("'docker' 'ps'", "/usr/bin/podman")
	if err != nil || !slices.Equal(got, []string{"/usr/bin/podman", "ps"}) {
		t.Fatalf("expected podman ps, got %q, %v", got, err)
	}
	for _, line := range []string{"'bash' '-c' 'id'", "'sh'", "'/usr/bin/docker' 'ps'"} {
		if _, err := containerCommand(line, "docker"); err == nil {
			t.Fatalf("expected %q to be refused", line)
		}
	}
}
