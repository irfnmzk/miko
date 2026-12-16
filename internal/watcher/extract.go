package watcher

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/irfnmzk/miko/internal/routine"
)

const wholeResultKey = "result"

type Filter struct {
	Items string
	Key   string
	Watch []string
}

type Item struct {
	Key     string
	Watched []string
	Body    string
}

func (filter Filter) watchesWholeResult() bool {
	return filter.Items == ""
}

func (filter Filter) Extract(result string) ([]Item, error) {
	if filter.watchesWholeResult() {
		return []Item{wholeResultItem(result)}, nil
	}
	var parsed any
	decoder := json.NewDecoder(strings.NewReader(result))
	decoder.UseNumber()
	if err := decoder.Decode(&parsed); err != nil {
		return nil, errors.New("the result is not JSON; leave items out to watch the whole result instead")
	}
	found, err := walk(parsed, filter.Items)
	if err != nil {
		return nil, err
	}
	list, isList := found.([]any)
	if !isList {
		return nil, fmt.Errorf("items %q is not a list; it holds %s", filter.Items, describeValue(found))
	}
	return filter.itemsOf(list)
}

func wholeResultItem(result string) Item {
	digest := sha256.Sum256([]byte(result))
	return Item{Key: wholeResultKey, Watched: []string{hex.EncodeToString(digest[:])}, Body: result}
}

func (filter Filter) itemsOf(list []any) ([]Item, error) {
	items := []Item{}
	seenKeys := map[string]bool{}
	for _, entry := range list {
		key, err := walk(entry, filter.Key)
		if err != nil || key == nil {
			continue
		}
		keyText := valueText(key)
		if seenKeys[keyText] {
			continue
		}
		seenKeys[keyText] = true
		items = append(items, Item{Key: keyText, Watched: filter.watchedValues(entry), Body: compact(entry)})
	}
	if len(list) > 0 && len(items) == 0 {
		return nil, fmt.Errorf("no item has key %q; an item looks like %s", filter.Key, routine.Shorten(compact(list[0]), 300))
	}
	return items, nil
}

func (filter Filter) watchedValues(entry any) []string {
	values := []string{}
	for _, path := range filter.Watch {
		value, err := walk(entry, path)
		if err != nil {
			values = append(values, "")
			continue
		}
		values = append(values, valueText(value))
	}
	return values
}

func walk(value any, path string) (any, error) {
	if path == "" || path == "." {
		return value, nil
	}
	current := value
	walked := []string{}
	for _, step := range strings.Split(path, ".") {
		next, err := stepInto(current, step)
		if err != nil {
			return nil, fmt.Errorf("%s has no %q: %w", placeName(walked), step, err)
		}
		walked = append(walked, step)
		current = next
	}
	return current, nil
}

func placeName(walked []string) string {
	if len(walked) == 0 {
		return "the top level"
	}
	return fmt.Sprintf("%q", strings.Join(walked, "."))
}

func stepInto(value any, step string) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		next, found := typed[step]
		if !found {
			return nil, fmt.Errorf("its keys are %s", keysOf(typed))
		}
		return next, nil
	case []any:
		index, err := strconv.Atoi(step)
		if err != nil || index < 0 || index >= len(typed) {
			return nil, fmt.Errorf("it is a list of %d; use a number from 0", len(typed))
		}
		return typed[index], nil
	}
	return nil, fmt.Errorf("it is %s", describeValue(value))
}

func keysOf(object map[string]any) string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if len(keys) > 20 {
		keys = append(keys[:20], "…")
	}
	return strings.Join(keys, ", ")
}

func describeValue(value any) string {
	switch typed := value.(type) {
	case map[string]any:
		return "an object with " + keysOf(typed)
	case []any:
		return fmt.Sprintf("a list of %d", len(typed))
	case nil:
		return "null"
	case string:
		return "text"
	}
	return "a value"
}

func valueText(value any) string {
	if text, isText := value.(string); isText {
		return text
	}
	return compact(value)
}

func compact(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.Encode(value)
	return strings.TrimSpace(buffer.String())
}
