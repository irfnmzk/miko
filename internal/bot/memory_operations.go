package bot

import (
	"errors"
	"fmt"
	"strings"
)

type memoryOperation struct {
	Action  string `json:"action"`
	Content string `json:"content"`
	OldText string `json:"old_text"`
}

func applyOperations(entries []string, operations []memoryOperation, limit int) ([]string, error) {
	if len(operations) == 0 {
		return nil, errors.New("give at least one operation")
	}
	result := append([]string(nil), entries...)
	for index, operation := range operations {
		next, err := applyOperation(result, operation)
		if err != nil {
			return nil, fmt.Errorf("operation %d (%s): %w", index+1, operation.Action, err)
		}
		result = next
	}
	result = cleanEntries(result)
	if size := entriesSize(result); size > limit {
		return nil, overLimit(entries, size, limit)
	}
	return result, nil
}

func applyOperation(entries []string, operation memoryOperation) ([]string, error) {
	content := strings.TrimSpace(operation.Content)
	switch operation.Action {
	case "add":
		if content == "" {
			return nil, errors.New("content is empty")
		}
		return append(entries, content), nil
	case "patch":
		if content == "" {
			return nil, errors.New("content is empty; use remove to drop an entry")
		}
		index, err := findEntry(entries, operation.OldText)
		if err != nil {
			return nil, err
		}
		patched := append([]string(nil), entries...)
		patched[index] = content
		return patched, nil
	case "remove":
		index, err := findEntry(entries, operation.OldText)
		if err != nil {
			return nil, err
		}
		return append(append([]string(nil), entries[:index]...), entries[index+1:]...), nil
	}
	return nil, errors.New("action must be add, patch or remove")
}

func findEntry(entries []string, oldText string) (int, error) {
	wanted := matchKey(oldText)
	if wanted == "" {
		return 0, errors.New("old_text is empty; quote part of the entry to change")
	}
	found := -1
	for index, entry := range entries {
		if !strings.Contains(matchKey(entry), wanted) {
			continue
		}
		if found >= 0 {
			return 0, errors.New("old_text matches more than one entry; quote more of it")
		}
		found = index
	}
	if found < 0 {
		return 0, errors.New("no entry contains old_text")
	}
	return found, nil
}

func overLimit(entries []string, size int, limit int) error {
	var builder strings.Builder
	fmt.Fprintf(&builder, "that would be %d of %d characters. Nothing was saved. In one call, merge or remove entries to make room, then add. Current entries:\n", size, limit)
	for index, entry := range entries {
		fmt.Fprintf(&builder, "%d. %s\n", index+1, shorten(entry, 160))
	}
	return errors.New(strings.TrimRight(builder.String(), "\n"))
}

func shorten(text string, limit int) string {
	runes := []rune(strings.ReplaceAll(text, "\n", " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit-1]) + "…"
}
