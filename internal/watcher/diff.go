package watcher

import (
	"encoding/json"
	"slices"
)

const maxSeenItems = 1000

type SeenItem struct {
	Key     string   `json:"key"`
	Watched []string `json:"watched,omitempty"`
}

type FieldChange struct {
	Field  string
	Before string
	After  string
}

type ChangedItem struct {
	Item   Item
	Fields []FieldChange
}

type Events struct {
	New     []Item
	Changed []ChangedItem
}

func (events Events) Count() int {
	return len(events.New) + len(events.Changed)
}

func DecodeSeen(encoded string) []SeenItem {
	seen := []SeenItem{}
	json.Unmarshal([]byte(encoded), &seen)
	return seen
}

func EncodeSeen(seen []SeenItem) string {
	encoded, _ := json.Marshal(seen)
	return string(encoded)
}

func Compare(seen []SeenItem, items []Item, watch []string) Events {
	before := map[string][]string{}
	for _, entry := range seen {
		before[entry.Key] = entry.Watched
	}
	events := Events{}
	for _, item := range items {
		watched, known := before[item.Key]
		if !known {
			events.New = append(events.New, item)
			continue
		}
		if fields := changedFields(watch, watched, item.Watched); len(fields) > 0 {
			events.Changed = append(events.Changed, ChangedItem{Item: item, Fields: fields})
		}
	}
	return events
}

func changedFields(watch []string, before []string, after []string) []FieldChange {
	if slices.Equal(before, after) {
		return nil
	}
	fields := []FieldChange{}
	for index, value := range after {
		previous := ""
		if index < len(before) {
			previous = before[index]
		}
		if previous == value {
			continue
		}
		fields = append(fields, FieldChange{Field: fieldName(watch, index), Before: previous, After: value})
	}
	return fields
}

func fieldName(watch []string, index int) string {
	if index < len(watch) {
		return watch[index]
	}
	return "content"
}

func Remember(seen []SeenItem, items []Item) []SeenItem {
	remembered := make([]SeenItem, 0, len(items)+len(seen))
	current := map[string]bool{}
	for _, item := range items {
		if current[item.Key] {
			continue
		}
		current[item.Key] = true
		remembered = append(remembered, SeenItem{Key: item.Key, Watched: item.Watched})
	}
	for _, entry := range seen {
		if !current[entry.Key] {
			remembered = append(remembered, entry)
		}
	}
	if len(remembered) > maxSeenItems {
		remembered = remembered[:maxSeenItems]
	}
	return remembered
}
