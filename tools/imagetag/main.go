package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const (
	tagFile      = "internal/computer/image_tag.go"
	agentCommand = "./cmd/miko-computer-agent"
	modulePath   = "github.com/irfnmzk/miko"
)

var imageFolders = []string{
	"internal/computer/image",
	"internal/agent",
	"cmd/miko-computer-agent",
}

var sharedFiles = []string{
	"internal/api/computer_join.go",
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
	modules, err := agentModules()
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
	for _, module := range modules {
		digest.Write([]byte(module))
		digest.Write([]byte{0})
	}
	return hex.EncodeToString(digest.Sum(nil)[:6]), nil
}

func sourceFiles() ([]string, error) {
	files := append([]string{}, sharedFiles...)
	for _, root := range imageFolders {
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

func agentModules() ([]string, error) {
	lines, err := goList(`{{if .Module}}{{if ne .Module.Path "` + modulePath + `"}}{{.Module.Path}}@{{.Module.Version}}{{end}}{{end}}`)
	if err != nil {
		return nil, err
	}
	return unique(lines), nil
}

func agentPackages() ([]string, error) {
	lines, err := goList(`{{if .Module}}{{if eq .Module.Path "` + modulePath + `"}}{{.ImportPath}}{{end}}{{end}}`)
	if err != nil {
		return nil, err
	}
	return unique(lines), nil
}

func goList(format string) ([]string, error) {
	command := exec.Command("go", "list", "-deps", "-f", format, agentCommand)
	command.Env = append(os.Environ(), "GOOS=linux", "CGO_ENABLED=0")
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("list the agent's packages: %w", err)
	}
	return strings.Fields(string(output)), nil
}

func unique(lines []string) []string {
	seen := map[string]bool{}
	kept := []string{}
	for _, line := range lines {
		if !seen[line] {
			seen[line] = true
			kept = append(kept, line)
		}
	}
	sort.Strings(kept)
	return kept
}
