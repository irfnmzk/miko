package bot

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	memoryCharLimit = 4000
	userCharLimit   = 2000
	entryDelimiter  = "\n§\n"
)

type memoryBook struct {
	target string
	limit  int
	title  string
}

var (
	notesBook = memoryBook{target: identityMemory, limit: memoryCharLimit, title: "Memory"}
	userBook  = memoryBook{target: identityUser, limit: userCharLimit, title: "About the user"}
)

func bookFor(target string) (memoryBook, bool) {
	switch strings.TrimSpace(target) {
	case notesBook.target:
		return notesBook, true
	case userBook.target:
		return userBook, true
	}
	return memoryBook{}, false
}

func parseEntries(text string) []string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return nil
	}
	if strings.Contains(text, entryDelimiter) {
		return cleanEntries(strings.Split(text, entryDelimiter))
	}
	return cleanEntries(splitBullets(text))
}

func splitBullets(text string) []string {
	entries := []string{}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		startsEntry := strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ")
		if startsEntry || len(entries) == 0 {
			entries = append(entries, strings.TrimSpace(strings.TrimLeft(trimmed, "-* ")))
			continue
		}
		if trimmed != "" {
			entries[len(entries)-1] += "\n" + trimmed
		}
	}
	return entries
}

func cleanEntries(entries []string) []string {
	cleaned := []string{}
	seen := map[string]bool{}
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		key := matchKey(entry)
		if entry == "" || seen[key] {
			continue
		}
		seen[key] = true
		cleaned = append(cleaned, entry)
	}
	return cleaned
}

func joinEntries(entries []string) string {
	return strings.Join(entries, entryDelimiter)
}

func entriesSize(entries []string) int {
	return utf8.RuneCountInString(joinEntries(entries))
}

var matchReplacer = strings.NewReplacer("‘", "'", "’", "'", "“", `"`, "”", `"`, "–", "-", "—", "-")

func matchKey(text string) string {
	return strings.Join(strings.Fields(strings.ToLower(matchReplacer.Replace(text))), " ")
}

func (service *Service) readBook(ctx context.Context, botID string, book memoryBook) []string {
	return parseEntries(service.identityText(ctx, botID, book.target))
}

func gauge(entries []string, limit int) string {
	used := entriesSize(entries)
	return fmt.Sprintf("%d%% full, %d of %d characters", used*100/limit, used, limit)
}

func bookSection(book memoryBook, entries []string, hint string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "\n%s (%s; %s):\n", book.title, gauge(entries, book.limit), hint)
	if len(entries) == 0 {
		builder.WriteString("(empty)\n")
		return builder.String()
	}
	builder.WriteString(joinEntries(entries) + "\n")
	if entriesSize(entries) > book.limit {
		fmt.Fprintf(&builder, "This is over the limit; merge or remove entries with the memory tool (target %q).\n", book.target)
	}
	return builder.String()
}
