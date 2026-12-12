package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type finding struct {
	path string
	line int
}

var skippedFolders = map[string]bool{
	".git":         true,
	".dev":         true,
	"node_modules": true,
	"dist":         true,
	"bin":          true,
}

func main() {
	roots := os.Args[1:]
	if len(roots) == 0 {
		roots = []string{"."}
	}
	var findings []finding
	for _, root := range roots {
		found, err := scanTree(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		findings = append(findings, found...)
	}
	for _, problem := range findings {
		fmt.Printf("%s:%d: comments are not allowed in miko\n", problem.path, problem.line)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func scanTree(root string) ([]finding, error) {
	var findings []finding
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && skippedFolders[entry.Name()] {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		found, err := scanFile(path)
		if err != nil {
			return err
		}
		findings = append(findings, found...)
		return nil
	})
	return findings, err
}

func scanFile(path string) ([]finding, error) {
	switch filepath.Ext(path) {
	case ".go":
		return scanGo(path)
	case ".css":
		return scanText(path, cssCommentLines)
	case ".sql":
		return scanText(path, sqlCommentLines)
	default:
		return nil, nil
	}
}

func scanGo(path string) ([]finding, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	files := token.NewFileSet()
	file := files.AddFile(path, files.Base(), len(source))
	var goScanner scanner.Scanner
	goScanner.Init(file, source, nil, scanner.ScanComments)
	var findings []finding
	for {
		position, kind, literal := goScanner.Scan()
		if kind == token.EOF {
			return findings, nil
		}
		if kind == token.COMMENT && !isCompilerDirective(literal) {
			findings = append(findings, finding{path: path, line: files.Position(position).Line})
		}
	}
}

func isCompilerDirective(comment string) bool {
	return strings.HasPrefix(comment, "//go:")
}

func scanText(path string, commentLines func(string) []int) ([]finding, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var findings []finding
	for _, line := range commentLines(string(source)) {
		findings = append(findings, finding{path: path, line: line})
	}
	return findings, nil
}

func cssCommentLines(source string) []int {
	return commentLines(source, false)
}

func sqlCommentLines(source string) []int {
	return commentLines(source, true)
}

func commentLines(source string, dashComments bool) []int {
	var lines []int
	line := 1
	var quote byte
	for index := 0; index < len(source); index++ {
		character := source[index]
		if character == '\n' {
			line++
		}
		if quote != 0 {
			if character == '\\' {
				index++
			} else if character == quote {
				quote = 0
			}
			continue
		}
		switch {
		case character == '"' || character == '\'':
			quote = character
		case strings.HasPrefix(source[index:], "/*"):
			lines = append(lines, line)
			end := strings.Index(source[index+2:], "*/")
			if end < 0 {
				return lines
			}
			line += strings.Count(source[index:index+2+end], "\n")
			index += end + 3
		case dashComments && strings.HasPrefix(source[index:], "--"):
			lines = append(lines, line)
			end := strings.IndexByte(source[index:], '\n')
			if end < 0 {
				return lines
			}
			index += end - 1
		}
	}
	return lines
}
