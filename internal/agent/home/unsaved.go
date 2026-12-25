package home

import (
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type UnsavedItem struct {
	Name   string `json:"name"`
	Folder bool   `json:"folder"`
	Bytes  int64  `json:"bytes"`
}

func WriteUnsaved(output io.Writer, root string) error {
	items, err := unsavedItems(root)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(items)
}

func unsavedItems(root string) ([]UnsavedItem, error) {
	manifest, err := Scan(root)
	if err != nil {
		return nil, err
	}
	saved := map[string]bool{}
	for each := range manifest {
		topLevel, _, _ := strings.Cut(each, "/")
		saved[topLevel] = true
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	items := []UnsavedItem{}
	for _, entry := range entries {
		if saved[entry.Name()] || isNotWorthListing(entry.Name()) {
			continue
		}
		if size := sizeOf(filepath.Join(root, entry.Name())); size > 0 {
			items = append(items, UnsavedItem{Name: entry.Name(), Folder: entry.IsDir(), Bytes: size})
		}
	}
	sort.SliceStable(items, func(left, right int) bool { return items[left].Bytes > items[right].Bytes })
	return items, nil
}

func isNotWorthListing(topLevel string) bool {
	switch topLevel {
	case ".bashrc", ".profile", ".bash_logout", ".bash_history", ".sudo_as_admin_successful":
		return true
	}
	return isAlwaysSaved(topLevel) || isMikoFile(topLevel) || isBuildOrCacheFolder(topLevel)
}

func sizeOf(item string) int64 {
	var total int64
	filepath.WalkDir(item, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}
