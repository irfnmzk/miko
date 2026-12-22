package machinetools

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxOutputLines = 2000
	maxOutputBytes = 50 * 1024
)

type truncation struct {
	content         string
	truncated       bool
	byBytes         bool
	totalLines      int
	shownLines      int
	firstLineLarge  bool
	lastLinePartial bool
}

func splitLines(text string) []string {
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

func truncateHead(text string) truncation {
	lines := splitLines(text)
	result := truncation{totalLines: len(lines)}
	if len(lines) > 0 && len(lines[0]) > maxOutputBytes {
		result.truncated, result.byBytes, result.firstLineLarge = true, true, true
		return result
	}
	size := 0
	kept := 0
	for kept < len(lines) && kept < maxOutputLines {
		lineSize := len(lines[kept])
		if kept > 0 {
			lineSize++
		}
		if size+lineSize > maxOutputBytes {
			result.byBytes = true
			break
		}
		size += lineSize
		kept++
	}
	result.shownLines = kept
	result.truncated = kept < len(lines)
	result.content = strings.Join(lines[:kept], "\n")
	return result
}

func truncateTail(text string) truncation {
	lines := splitLines(text)
	result := truncation{totalLines: len(lines)}
	size := 0
	start := len(lines)
	for start > 0 && len(lines)-start < maxOutputLines {
		lineSize := len(lines[start-1])
		if start < len(lines) {
			lineSize++
		}
		if size+lineSize > maxOutputBytes {
			result.byBytes = true
			break
		}
		size += lineSize
		start--
	}
	if start == len(lines) && len(lines) > 0 {
		result.truncated, result.byBytes, result.lastLinePartial = true, true, true
		result.shownLines = 1
		result.content = lastBytes(lines[len(lines)-1], maxOutputBytes)
		return result
	}
	result.shownLines = len(lines) - start
	result.truncated = start > 0
	result.content = strings.Join(lines[start:], "\n")
	return result
}

func lastBytes(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	start := len(text) - limit
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}
	return text[start:]
}

func formatSize(bytes int) string {
	switch {
	case bytes < 1024:
		return fmt.Sprintf("%dB", bytes)
	case bytes < 1024*1024:
		return fmt.Sprintf("%.1fKB", float64(bytes)/1024)
	default:
		return fmt.Sprintf("%.1fMB", float64(bytes)/(1024*1024))
	}
}
