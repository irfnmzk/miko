package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/routine"
)

const listedRunCount = 5

const scheduleDescription = `When to run, in the user's local time. Exactly one of: {"daily": "08:00"}, {"weekdays": ["mon", "fri"], "at": "09:30"}, {"every": "30m"} or {"every": "2h"}, {"once": "2026-12-20T10:00"}.`

var createRoutineSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "name": {"type": "string", "description": "Short name the user will recognize, such as GitHub check."},
    "instructions": {"type": "string", "description": "The standing request: what to do on each run, written so it still makes sense weeks from now."},
    "schedule": {"type": "object", "description": ` + fmt.Sprintf("%q", scheduleDescription) + `}
  },
  "required": ["name", "instructions", "schedule"]
}`)

var updateRoutineSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "routine": {"type": "string", "description": "The routine's name or id."},
    "name": {"type": "string"},
    "instructions": {"type": "string"},
    "schedule": {"type": "object", "description": ` + fmt.Sprintf("%q", scheduleDescription) + `},
    "paused": {"type": "boolean"}
  },
  "required": ["routine"]
}`)

var deleteRoutineSchema = json.RawMessage(`{
  "type": "object",
  "properties": {"routine": {"type": "string", "description": "The routine's name or id."}},
  "required": ["routine"]
}`)

var listRoutinesSchema = json.RawMessage(`{"type": "object", "properties": {}}`)

func routineTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "create_routine", Description: "Create a routine: work you run on your own on a schedule, beside your main chat. Use it for work at set times, like a Monday report; to react when something changes in an outside service, use create_watcher. Each run reaches your main chat only with message_main_chat.", InputSchema: createRoutineSchema},
		{Name: "update_routine", Description: "Change a routine's name, instructions or schedule, or pause and resume it. Only the fields you pass change.", InputSchema: updateRoutineSchema},
		{Name: "delete_routine", Description: "Delete a routine for good.", InputSchema: deleteRoutineSchema},
		{Name: "list_routines", Description: "List your routines with their schedules, instructions and last 5 results.", InputSchema: listRoutinesSchema},
	}
}

func (box toolbox) callRoutineTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	routines := box.service.options.Routines
	if routines == nil {
		return "", errors.New("routines are not available in this workspace")
	}
	switch name {
	case "create_routine":
		return box.createRoutine(ctx, routines, arguments)
	case "update_routine":
		return box.updateRoutine(ctx, routines, arguments)
	case "delete_routine":
		return box.deleteRoutine(ctx, routines, arguments)
	}
	return box.listRoutines(ctx, routines)
}

func (box toolbox) createRoutine(ctx context.Context, routines *routine.Service, arguments json.RawMessage) (string, error) {
	var input struct {
		Name         string          `json:"name"`
		Instructions string          `json:"instructions"`
		Schedule     json.RawMessage `json:"schedule"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with name, instructions and schedule")
	}
	created, err := routines.Create(ctx, box.botID, input.Name, input.Instructions, input.Schedule)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Created %q: %s.", created.Name, routines.Describe(created)), nil
}

func (box toolbox) updateRoutine(ctx context.Context, routines *routine.Service, arguments json.RawMessage) (string, error) {
	var input struct {
		Routine string `json:"routine"`
		routine.Change
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with routine and the fields to change")
	}
	updated, err := routines.Update(ctx, box.botID, input.Routine, input.Change)
	if err != nil {
		return "", err
	}
	state := routines.Describe(updated)
	if updated.Paused {
		state += ", paused"
	}
	return fmt.Sprintf("Updated %q: %s.", updated.Name, state), nil
}

func (box toolbox) deleteRoutine(ctx context.Context, routines *routine.Service, arguments json.RawMessage) (string, error) {
	var input struct {
		Routine string `json:"routine"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with routine")
	}
	if err := routines.Delete(ctx, box.botID, input.Routine); err != nil {
		return "", err
	}
	return "Deleted.", nil
}

func (box toolbox) listRoutines(ctx context.Context, routines *routine.Service) (string, error) {
	listed, err := routines.Routines(ctx, box.botID)
	if err != nil {
		return "", err
	}
	if len(listed) == 0 {
		return "You have no routines.", nil
	}
	var builder strings.Builder
	for _, each := range listed {
		state := routines.Describe(each)
		if each.Paused {
			state += ", paused"
		}
		fmt.Fprintf(&builder, "- %s (id %s, %s)\n  Instructions: %s\n", each.Name, each.ID, state, each.Instructions)
		results := routines.RecentResults(ctx, each.ID, listedRunCount)
		if len(results) > 0 {
			builder.WriteString("  Last runs, newest first:\n")
		}
		for _, result := range results {
			builder.WriteString("  - " + result + "\n")
		}
	}
	return builder.String(), nil
}
