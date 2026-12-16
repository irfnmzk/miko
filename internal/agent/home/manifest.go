package home

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

type Entry struct {
	Path    string `json:"p"`
	Size    int64  `json:"s"`
	ModTime int64  `json:"m"`
	Mode    uint32 `json:"x"`
	Link    string `json:"l,omitempty"`
}

type Manifest map[string]Entry

func (entry Entry) sameAs(other Entry) bool {
	return entry.Size == other.Size && entry.ModTime == other.ModTime && entry.Mode == other.Mode && entry.Link == other.Link
}

func (manifest Manifest) Bytes() int64 {
	var total int64
	for _, entry := range manifest {
		total += entry.Size
	}
	return total
}

func (manifest Manifest) sortedPaths() []string {
	paths := make([]string, 0, len(manifest))
	for each := range manifest {
		paths = append(paths, each)
	}
	sort.Strings(paths)
	return paths
}

func ReadManifest(input io.Reader) (Manifest, error) {
	manifest := Manifest{}
	if input == nil {
		return manifest, nil
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry Entry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("read the save list: %w", err)
		}
		if !ValidPath(entry.Path) {
			return nil, fmt.Errorf("read the save list: bad path %q", entry.Path)
		}
		manifest[entry.Path] = entry
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read the save list: %w", err)
	}
	return manifest, nil
}

func WriteManifest(output io.Writer, manifest Manifest) error {
	writer := bufio.NewWriter(output)
	encoder := json.NewEncoder(writer)
	for _, each := range manifest.sortedPaths() {
		if err := encoder.Encode(manifest[each]); err != nil {
			return fmt.Errorf("write the save list: %w", err)
		}
	}
	return writer.Flush()
}

func ValidPath(name string) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") || strings.ContainsRune(name, 0) {
		return false
	}
	if path.Clean(name) != name {
		return false
	}
	return name != ".." && !strings.HasPrefix(name, "../")
}
