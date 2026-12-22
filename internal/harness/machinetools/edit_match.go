package machinetools

import (
	"fmt"
	"sort"
	"strings"
)

type replacement struct {
	OldText string `json:"oldText"`
	NewText string `json:"newText"`
}

type match struct {
	index  int
	start  int
	length int
	text   string
}

var fuzzyReplacer = strings.NewReplacer(
	"\u2018", "'", "\u2019", "'", "\u201A", "'", "\u201B", "'",
	"\u201C", `"`, "\u201D", `"`, "\u201E", `"`, "\u201F", `"`,
	"\u2010", "-", "\u2011", "-", "\u2012", "-", "\u2013", "-", "\u2014", "-", "\u2015", "-", "\u2212", "-",
	"\u00A0", " ", "\u2002", " ", "\u2003", " ", "\u2004", " ", "\u2005", " ", "\u2006", " ",
	"\u2007", " ", "\u2008", " ", "\u2009", " ", "\u200A", " ", "\u202F", " ", "\u205F", " ", "\u3000", " ",
)

func normalizeForFuzzyMatch(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		lines[index] = fuzzyReplacer.Replace(strings.TrimRight(line, " \t"))
	}
	return strings.Join(lines, "\n")
}

func applyReplacements(content string, edits []replacement, displayPath string) (string, string) {
	single := len(edits) == 1
	for index, edit := range edits {
		if edit.OldText == "" {
			return "", emptyOldTextProblem(single, index, displayPath)
		}
	}
	normalized := normalizeForFuzzyMatch(content)
	fuzzy := false
	for _, edit := range edits {
		if !strings.Contains(content, edit.OldText) {
			fuzzy = true
		}
	}
	searched := content
	if fuzzy {
		searched = normalized
	}
	matches, problem := findMatches(searched, normalized, edits, fuzzy, displayPath)
	if problem != "" {
		return "", problem
	}
	result := replaceFromEnd(content, matches)
	if fuzzy {
		result, problem = replaceWholeLines(content, normalized, matches, displayPath)
	}
	if problem != "" {
		return "", problem
	}
	if result == content {
		return "", identicalProblem(single, displayPath)
	}
	return result, ""
}

func findMatches(searched string, normalized string, edits []replacement, fuzzy bool, displayPath string) ([]match, string) {
	single := len(edits) == 1
	matches := make([]match, 0, len(edits))
	for index, edit := range edits {
		oldText := edit.OldText
		if fuzzy {
			oldText = normalizeForFuzzyMatch(oldText)
		}
		start := strings.Index(searched, oldText)
		if start < 0 {
			return nil, notFoundProblem(single, index, displayPath)
		}
		occurrences := strings.Count(normalized, normalizeForFuzzyMatch(edit.OldText))
		if occurrences > 1 {
			return nil, duplicateProblem(single, index, occurrences, displayPath)
		}
		matches = append(matches, match{index: index, start: start, length: len(oldText), text: edit.NewText})
	}
	sort.Slice(matches, func(left, right int) bool { return matches[left].start < matches[right].start })
	for position := 1; position < len(matches); position++ {
		previous, current := matches[position-1], matches[position]
		if previous.start+previous.length > current.start {
			return nil, fmt.Sprintf("edits[%d] and edits[%d] overlap in %s. Merge them into one edit or target disjoint regions.",
				previous.index, current.index, displayPath)
		}
	}
	return matches, ""
}

func replaceFromEnd(content string, matches []match) string {
	for position := len(matches) - 1; position >= 0; position-- {
		found := matches[position]
		content = content[:found.start] + found.text + content[found.start+found.length:]
	}
	return content
}

func replaceWholeLines(original string, normalized string, matches []match, displayPath string) (string, string) {
	originalLines := strings.Split(original, "\n")
	lineStarts := lineOffsets(normalized)
	var result strings.Builder
	nextLine := 0
	for _, found := range matches {
		firstLine := lineAt(lineStarts, found.start)
		lastLine := lineAt(lineStarts, found.start+found.length)
		if firstLine < nextLine {
			return "", fmt.Sprintf("edits[%d] touches a line another edit also changes in %s. Merge them into one edit.", found.index, displayPath)
		}
		writeLines(&result, originalLines[nextLine:firstLine])
		blockStart := lineStarts[firstLine]
		blockEnd := lineEnd(normalized, lineStarts, lastLine)
		block := normalized[blockStart:found.start] + found.text + normalized[found.start+found.length:blockEnd]
		result.WriteString(block)
		result.WriteString("\n")
		nextLine = lastLine + 1
	}
	writeLines(&result, originalLines[nextLine:])
	return strings.TrimSuffix(result.String(), "\n"), ""
}

func writeLines(builder *strings.Builder, lines []string) {
	for _, line := range lines {
		builder.WriteString(line)
		builder.WriteString("\n")
	}
}

func lineOffsets(text string) []int {
	offsets := []int{0}
	for index := 0; index < len(text); index++ {
		if text[index] == '\n' {
			offsets = append(offsets, index+1)
		}
	}
	return offsets
}

func lineAt(offsets []int, position int) int {
	return sort.Search(len(offsets), func(index int) bool { return offsets[index] > position }) - 1
}

func lineEnd(text string, offsets []int, line int) int {
	if line+1 < len(offsets) {
		return offsets[line+1] - 1
	}
	return len(text)
}

func emptyOldTextProblem(single bool, index int, displayPath string) string {
	if single {
		return fmt.Sprintf("oldText must not be empty in %s.", displayPath)
	}
	return fmt.Sprintf("edits[%d].oldText must not be empty in %s.", index, displayPath)
}

func notFoundProblem(single bool, index int, displayPath string) string {
	if single {
		return fmt.Sprintf("Could not find the exact text in %s. The old text must match exactly including all whitespace and newlines.", displayPath)
	}
	return fmt.Sprintf("Could not find edits[%d] in %s. The oldText must match exactly including all whitespace and newlines.", index, displayPath)
}

func duplicateProblem(single bool, index int, occurrences int, displayPath string) string {
	if single {
		return fmt.Sprintf("Found %d occurrences of the text in %s. The text must be unique. Please provide more context to make it unique.", occurrences, displayPath)
	}
	return fmt.Sprintf("Found %d occurrences of edits[%d] in %s. Each oldText must be unique. Please provide more context to make it unique.", occurrences, index, displayPath)
}

func identicalProblem(single bool, displayPath string) string {
	if single {
		return fmt.Sprintf("No changes made to %s. The replacement produced identical content. This might indicate an issue with special characters or the text not existing as expected.", displayPath)
	}
	return fmt.Sprintf("No changes made to %s. The replacements produced identical content.", displayPath)
}
