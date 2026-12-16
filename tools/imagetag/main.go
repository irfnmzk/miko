package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const tagFile = "internal/computer/image_tag.go"

var imageSources = []string{
	"internal/computer/image",
	"internal/agent",
	"cmd/miko-computer-agent",
}

func main() {
	printOnly := flag.Bool("print", false, "print the tag instead of writing "+tagFile)
	flag.Parse()
	tag, err := imageTag()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *printOnly {
		fmt.Println(tag)
		return
	}
	content := fmt.Sprintf("package computer\n\nconst ImageTag = %q\n", tag)
	if err := os.WriteFile(tagFile, []byte(content), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func imageTag() (string, error) {
	files, err := sourceFiles()
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	for _, path := range files {
		content, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", path, err)
		}
		digest.Write([]byte(filepath.ToSlash(path)))
		digest.Write([]byte{0})
		digest.Write(content)
		digest.Write([]byte{0})
	}
	return hex.EncodeToString(digest.Sum(nil)[:6]), nil
}

func sourceFiles() ([]string, error) {
	files := []string{}
	for _, root := range imageSources {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", root, err)
		}
	}
	sort.Strings(files)
	return files, nil
}
