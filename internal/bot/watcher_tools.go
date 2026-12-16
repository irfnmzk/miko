package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/watcher"
)

const watcherProperties = `
    "name": {"type": "string", "description": "Short name the user will recognize, such as Review requests."},
    "tool": {"type": "string", "description": "The outside tool to call, as find_tools names it (connection__tool). It must run without asking the user."},
    "arguments": {"type": "object", "description": "The tool's arguments, the same you would pass to use_tool. They stay the same on every check."},
    "items": {"type": "string", "description": "Dot path to the list in the result, such as data.issues, or . when the result is the list. Leave out to watch the whole result and wake when any of it changes."},
    "key": {"type": "string", "description": "Dot path inside one item that names it, such as id or issue.number. Needed with items."},
    "watch": {"type": "array", "items": {"type": "string"}, "description": "Dot paths inside an item whose change should wake you, such as state. Leave out to wake only for new items."},
    "every": {"type": "string", "description": "How often to check, at least 5m, such as 10m or 1h."},
    "between": {"type": "array", "items": {"type": "string"}, "description": "Only check between these local times, such as [\"07:00\", \"22:00\"]; may cross midnight. Leave out to check all day."},
    "days": {"type": "array", "items": {"type": "string"}, "description": "Only check on these days: mon, tue, wed, thu, fri, sat, sun. Leave out for every day."},
    "instruction": {"type": "string", "description": "The standing request: what to do with what changed, written so it still makes sense weeks from now."}`

var createWatcherSchema = json.RawMessage(`{
  "type": "object",
  "properties": {` + watcherProperties + `
  },
  "required": ["name", "tool", "every", "instruction"]
}`)

var updateWatcherSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "watcher": {"type": "string", "description": "The watcher's name or id."},` + watcherProperties + `,
    "paused": {"type": "boolean"}
  },
  "required": ["watcher"]
}`)

var deleteWatcherSchema = json.RawMessage(`{
  "type": "object",
  "properties": {"watcher": {"type": "string", "description": "The watcher's name or id."}},
  "required": ["watcher"]
}`)

func watcherTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "create_watcher", Description: "Create a watcher: miko calls one outside tool on a schedule, without you, and wakes you only when its result changes: a new item in a list, or a watched field of an item changing. Use it to react when something happens. Call the tool once with use_tool first to see the shape of its result. Returns what it found now; those items are the starting point and do not wake you.", InputSchema: createWatcherSchema},
		{Name: "update_watcher", Description: "Change a watcher, or pause and resume it. Only the fields you pass change; pass [] to clear between, days or watch. Changing the tool, arguments, items, key or watch starts it again from what the tool returns now.", InputSchema: updateWatcherSchema},
		{Name: "delete_watcher", Description: "Delete a watcher for good.", InputSchema: deleteWatcherSchema},
		{Name: "list_watchers", Description: "List your watchers with their tool, schedule, state and last 5 runs.", InputSchema: listRoutinesSchema},
	}
}

func (box toolbox) callWatcherTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	watchers := box.service.options.Watchers
	if watchers == nil {
		return "", errors.New("watchers are not available in this workspace")
	}
	switch name {
	case "create_watcher":
		return box.createWatcher(ctx, watchers, arguments)
	case "update_watcher":
		return box.updateWatcher(ctx, watchers, arguments)
	case "delete_watcher":
		return box.deleteWatcher(ctx, watchers, arguments)
	}
	return box.listWatchers(ctx, watchers)
}

func (box toolbox) createWatcher(ctx context.Context, watchers *watcher.Service, arguments json.RawMessage) (string, error) {
	var spec watcher.Spec
	if err := json.Unmarshal(arguments, &spec); err != nil {
		return "", errors.New("arguments must be an object with name, tool, every and instruction")
	}
	created, preview, err := watchers.Create(ctx, box.botID, spec)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Created %q: %s.\n%s", created.Name, watchers.Describe(created), preview.Describe()), nil
}

func (box toolbox) updateWatcher(ctx context.Context, watchers *watcher.Service, arguments json.RawMessage) (string, error) {
	var input struct {
		Watcher string `json:"watcher"`
		watcher.Change
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with watcher and the fields to change")
	}
	updated, preview, err := watchers.Update(ctx, box.botID, input.Watcher, input.Change)
	if err != nil {
		return "", err
	}
	text := fmt.Sprintf("Updated %q: %s.", updated.Name, watcherState(watchers, updated))
	if preview != nil {
		text += "\n" + preview.Describe()
	}
	return text, nil
}

func (box toolbox) deleteWatcher(ctx context.Context, watchers *watcher.Service, arguments json.RawMessage) (string, error) {
	var input struct {
		Watcher string `json:"watcher"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with watcher")
	}
	if err := watchers.Delete(ctx, box.botID, input.Watcher); err != nil {
		return "", err
	}
	return "Deleted.", nil
}

func (box toolbox) listWatchers(ctx context.Context, watchers *watcher.Service) (string, error) {
	listed, err := watchers.Watchers(ctx, box.botID)
	if err != nil {
		return "", err
	}
	if len(listed) == 0 {
		return "You have no watchers.", nil
	}
	var builder strings.Builder
	for _, each := range listed {
		fmt.Fprintf(&builder, "- %s (id %s, %s)\n  Calls %s %s", each.Name, each.ID, watcherState(watchers, each), each.Tool, each.Arguments)
		if each.ItemsPath != "" {
			fmt.Fprintf(&builder, ", items %s, key %s, watch %s", each.ItemsPath, each.KeyPath, each.WatchPaths)
		}
		builder.WriteString("\n  Instruction: " + each.Instruction + "\n")
		if each.LastError != "" {
			fmt.Fprintf(&builder, "  Last check failed (%d in a row): %s\n", each.Failures, each.LastError)
		}
		writeRecentRuns(&builder, watchers.RecentResults(ctx, each.ID, listedRunCount))
	}
	return builder.String(), nil
}

func writeRecentRuns(builder *strings.Builder, results []string) {
	if len(results) > 0 {
		builder.WriteString("  Last runs, newest first:\n")
	}
	for _, result := range results {
		builder.WriteString("  - " + result + "\n")
	}
}
