package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const byteOrderMark = "\uFEFF"

const editDescription = "Edit a single file using exact text replacement. Every edits[].oldText must match a unique, non-overlapping region of the original file. If two changes affect the same block or nearby lines, merge them into one edit instead of emitting overlapping edits. Do not include large unchanged regions just to connect distant changes."

const editParameters = `{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "Path to the file to edit (relative or absolute)"},
    "edits": {
      "type": "array",
      "description": "One or more targeted replacements. Each edit is matched against the original file, not incrementally. Do not include overlapping or nested edits. If two changes touch the same block or nearby lines, merge them into one edit instead.",
      "items": {
        "type": "object",
        "properties": {
          "oldText": {"type": "string", "description": "Exact text for one targeted replacement. It must be unique in the original file and must not overlap with any other edits[].oldText in the same call."},
          "newText": {"type": "string", "description": "Replacement text for this targeted edit."}
        },
        "required": ["oldText", "newText"]
      }
    }
  },
  "required": ["path", "edits"]
}`

type editArguments struct {
	Path  string        `json:"path"`
	Edits []replacement `json:"edits"`
}

func editTool() builtInTool {
	return builtInTool{
		declaration: declare(toolEdit, editDescription, editParameters),
		snippet:     "Make precise file edits with exact text replacement, including multiple disjoint edits in one call",
		guidelines: []string{
			"Use edit for targeted changes. Batch changes to one file in a single call.",
			"Each edits[].oldText must exactly and uniquely match the original file. Keep matches short and non-overlapping; merge nearby changes without including large unchanged regions.",
		},
		kind: "edit",
		run:  runEdit,
	}
}

func runEdit(ctx context.Context, place workspace, raw json.RawMessage) toolOutcome {
	var arguments editArguments
	if problem := decodeArguments(toolEdit, prepareEditArguments(raw), &arguments, "path", "edits"); problem != "" {
		return failedOutcome(problem)
	}
	if len(arguments.Edits) == 0 {
		return failedOutcome("Edit tool input is invalid. edits must contain at least one replacement.")
	}
	target := place.resolve(arguments.Path)
	original, err := place.machine.ReadFile(ctx, target)
	if err != nil {
		return failedOutcome(fmt.Sprintf("Could not edit file: %s. Error code: %v.", arguments.Path, err))
	}
	text, hadMark := strings.CutPrefix(string(original), byteOrderMark)
	usesCRLF := strings.Contains(text, "\r\n")
	content := toLF(text)
	for index := range arguments.Edits {
		arguments.Edits[index].OldText = toLF(arguments.Edits[index].OldText)
		arguments.Edits[index].NewText = toLF(arguments.Edits[index].NewText)
	}
	edited, problem := applyReplacements(content, arguments.Edits, arguments.Path)
	if problem != "" {
		return failedOutcome(problem)
	}
	written := restoreEndings(edited, usesCRLF, hadMark)
	if err := place.machine.WriteFile(ctx, target, strings.NewReader(written)); err != nil {
		return failedOutcome(err.Error())
	}
	return toolOutcome{
		text:  fmt.Sprintf("Successfully replaced %d block(s) in %s.", len(arguments.Edits), arguments.Path),
		diffs: []harness.Diff{{Path: target, OldText: content, NewText: edited}},
	}
}

func toLF(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

func restoreEndings(text string, usesCRLF bool, hadMark bool) string {
	if usesCRLF {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	if hadMark {
		text = byteOrderMark + text
	}
	return text
}

func prepareEditArguments(raw json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return raw
	}
	edits := editsFrom(fields["edits"])
	var legacy replacement
	if json.Unmarshal(fields["oldText"], &legacy.OldText) == nil && json.Unmarshal(fields["newText"], &legacy.NewText) == nil {
		edits = append(edits, legacy)
		delete(fields, "oldText")
		delete(fields, "newText")
	}
	if edits == nil {
		return raw
	}
	encoded, err := json.Marshal(edits)
	if err != nil {
		return raw
	}
	fields["edits"] = encoded
	prepared, err := json.Marshal(fields)
	if err != nil {
		return raw
	}
	return prepared
}

func editsFrom(raw json.RawMessage) []replacement {
	if len(raw) == 0 {
		return nil
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		raw = json.RawMessage(text)
	}
	var list []replacement
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var single replacement
	if json.Unmarshal(raw, &single) == nil && single.OldText != "" {
		return []replacement{single}
	}
	return nil
}
