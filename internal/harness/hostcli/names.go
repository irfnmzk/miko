package hostcli

import (
	"crypto/rand"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var unsafeCharacters = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func SafeName(name string) string {
	return unsafeCharacters.ReplaceAllString(name, "_")
}

func NewUUID() string {
	random := make([]byte, 16)
	rand.Read(random)
	random[6] = random[6]&0x0f | 0x40
	random[8] = random[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", random[0:4], random[4:6], random[6:8], random[8:10], random[10:16])
}

func EnsureFolder(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return nil
}

func LastLines(text string, count int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	return strings.Join(lines, "\n")
}
