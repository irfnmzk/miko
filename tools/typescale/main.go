package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type finding struct {
	path  string
	line  int
	class string
}

var offScaleClass = regexp.MustCompile(`^(text-(\[(\d|\.|length:).*\]|lg|[2-9]?xl)|tracking-(tighter|tight|wide|wider|widest))$`)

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
		fmt.Printf("%s:%d: %s is off the type scale; use text-title, text-heading, text-subheading, text-label, text-chat or text-2xs to text-base\n", problem.path, problem.line, problem.class)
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
		if entry.IsDir() && entry.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if entry.IsDir() || !isScript(path) {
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

func isScript(path string) bool {
	return strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".tsx")
}

func scanFile(path string) ([]finding, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	return scanLines(path, bufio.NewScanner(file))
}

func scanLines(path string, lines *bufio.Scanner) ([]finding, error) {
	lines.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var findings []finding
	number := 0
	for lines.Scan() {
		number++
		for _, class := range offScaleClasses(lines.Text()) {
			findings = append(findings, finding{path: path, line: number, class: class})
		}
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return findings, nil
}

func offScaleClasses(line string) []string {
	var classes []string
	for _, word := range strings.FieldsFunc(line, isClassSeparator) {
		class := withoutVariants(word)
		if offScaleClass.MatchString(class) {
			classes = append(classes, class)
		}
	}
	return classes
}

func isClassSeparator(character rune) bool {
	return strings.ContainsRune(" \t\"'`{}(),", character)
}

func withoutVariants(word string) string {
	bracket := strings.LastIndex(word, "[")
	if strings.HasSuffix(word, "]") && bracket >= 0 {
		return word[strings.LastIndex(word[:bracket], ":")+1:]
	}
	return word[strings.LastIndex(word, ":")+1:]
}
