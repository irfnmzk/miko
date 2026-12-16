package watcher

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxNameCharacters        = 80
	maxInstructionCharacters = 4000
	maxArgumentsBytes        = 8 << 10
	maxWatchedFields         = 10
	shortestEvery            = 5 * time.Minute
	longestEvery             = 7 * 24 * time.Hour
)

type Spec struct {
	Name        string          `json:"name"`
	Tool        string          `json:"tool"`
	Arguments   json.RawMessage `json:"arguments"`
	Items       string          `json:"items"`
	Key         string          `json:"key"`
	Watch       []string        `json:"watch"`
	Every       string          `json:"every"`
	Between     []string        `json:"between"`
	Days        []string        `json:"days"`
	Instruction string          `json:"instruction"`
}

type Change struct {
	Name        *string          `json:"name"`
	Tool        *string          `json:"tool"`
	Arguments   *json.RawMessage `json:"arguments"`
	Items       *string          `json:"items"`
	Key         *string          `json:"key"`
	Watch       *[]string        `json:"watch"`
	Every       *string          `json:"every"`
	Between     *[]string        `json:"between"`
	Days        *[]string        `json:"days"`
	Instruction *string          `json:"instruction"`
	Paused      *bool            `json:"paused"`
}

type checkedSpec struct {
	name        string
	tool        string
	arguments   string
	filter      Filter
	every       time.Duration
	window      Window
	instruction string
}

func (spec Spec) check() (checkedSpec, error) {
	checked := checkedSpec{
		name:        strings.TrimSpace(spec.Name),
		tool:        strings.TrimSpace(spec.Tool),
		instruction: strings.TrimSpace(spec.Instruction),
		filter:      Filter{Items: strings.TrimSpace(spec.Items), Key: strings.TrimSpace(spec.Key), Watch: trimAll(spec.Watch)},
	}
	if err := checked.checkText(); err != nil {
		return checkedSpec{}, err
	}
	arguments, err := checkArguments(spec.Arguments)
	if err != nil {
		return checkedSpec{}, err
	}
	checked.arguments = arguments
	if err := checked.filter.check(); err != nil {
		return checkedSpec{}, err
	}
	if checked.every, err = checkEvery(spec.Every); err != nil {
		return checkedSpec{}, err
	}
	if checked.window, err = ParseWindow(spec.Between, spec.Days); err != nil {
		return checkedSpec{}, err
	}
	return checked, nil
}

func (checked checkedSpec) checkText() error {
	if checked.name == "" || checked.tool == "" || checked.instruction == "" {
		return errors.New("a watcher needs a name, a tool and an instruction")
	}
	if len(checked.name) > maxNameCharacters {
		return errors.New("the name is too long; keep it under 80 characters")
	}
	if len(checked.instruction) > maxInstructionCharacters {
		return errors.New("the instruction is too long; keep it under 4000 characters")
	}
	return nil
}

func checkArguments(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return "{}", nil
	}
	var object map[string]any
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return "", errors.New("arguments must be a JSON object, the same you would pass to use_tool")
	}
	if len(trimmed) > maxArgumentsBytes {
		return "", errors.New("the arguments are too long; keep them under 8 KB")
	}
	var buffer bytes.Buffer
	json.Compact(&buffer, trimmed)
	return buffer.String(), nil
}

func (filter Filter) check() error {
	if filter.watchesWholeResult() {
		if filter.Key != "" || len(filter.Watch) > 0 {
			return errors.New("key and watch need items, the path to the list in the result")
		}
		return nil
	}
	if filter.Key == "" {
		return errors.New(`items needs a key: the field that names an item, such as "id"`)
	}
	if len(filter.Watch) > maxWatchedFields {
		return fmt.Errorf("watch at most %d fields", maxWatchedFields)
	}
	if slices.Contains(filter.Watch, "") {
		return errors.New("watch holds an empty field name")
	}
	return nil
}

func checkEvery(every string) (time.Duration, error) {
	interval, err := time.ParseDuration(strings.TrimSpace(every))
	if err != nil {
		return 0, errors.New(`every must be minutes or hours such as "10m" or "1h"`)
	}
	if interval < shortestEvery {
		return 0, errors.New("every must be at least 5 minutes")
	}
	if interval > longestEvery {
		return 0, errors.New("every must be at most 7 days; use a routine for rarer checks")
	}
	return interval, nil
}

func specOf(watcher store.Watcher) Spec {
	window := DecodeWindow(watcher.Window)
	var watch []string
	json.Unmarshal([]byte(watcher.WatchPaths), &watch)
	return Spec{
		Name:        watcher.Name,
		Tool:        watcher.Tool,
		Arguments:   json.RawMessage(watcher.Arguments),
		Items:       watcher.ItemsPath,
		Key:         watcher.KeyPath,
		Watch:       watch,
		Every:       watcher.Every.String(),
		Between:     window.Between,
		Days:        window.Days,
		Instruction: watcher.Instruction,
	}
}

func (change Change) applyTo(spec Spec) Spec {
	spec.Name = textOr(change.Name, spec.Name)
	spec.Tool = textOr(change.Tool, spec.Tool)
	spec.Items = textOr(change.Items, spec.Items)
	spec.Key = textOr(change.Key, spec.Key)
	spec.Every = textOr(change.Every, spec.Every)
	spec.Instruction = textOr(change.Instruction, spec.Instruction)
	spec.Watch = listOr(change.Watch, spec.Watch)
	spec.Between = listOr(change.Between, spec.Between)
	spec.Days = listOr(change.Days, spec.Days)
	if change.Arguments != nil {
		spec.Arguments = *change.Arguments
	}
	return spec
}

func textOr(changed *string, current string) string {
	if changed == nil {
		return current
	}
	return *changed
}

func listOr(changed *[]string, current []string) []string {
	if changed == nil {
		return current
	}
	return *changed
}

func (checked checkedSpec) fill(watcher *store.Watcher) {
	watch, _ := json.Marshal(checked.filter.Watch)
	watcher.Name = checked.name
	watcher.Tool = checked.tool
	watcher.Arguments = checked.arguments
	watcher.ItemsPath = checked.filter.Items
	watcher.KeyPath = checked.filter.Key
	watcher.WatchPaths = string(watch)
	watcher.Every = checked.every
	watcher.Window = checked.window.Encode()
	watcher.Instruction = checked.instruction
}

func pollChanged(before store.Watcher, after store.Watcher) bool {
	return before.Tool != after.Tool || before.Arguments != after.Arguments || before.ItemsPath != after.ItemsPath ||
		before.KeyPath != after.KeyPath || before.WatchPaths != after.WatchPaths
}

func filterOf(watcher store.Watcher) Filter {
	var watch []string
	json.Unmarshal([]byte(watcher.WatchPaths), &watch)
	return Filter{Items: watcher.ItemsPath, Key: watcher.KeyPath, Watch: watch}
}
