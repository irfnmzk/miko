package miko

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type flexible float64

func (number *flexible) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if string(trimmed) == "null" {
		return nil
	}
	var text string
	if json.Unmarshal(trimmed, &text) == nil {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil {
			return fmt.Errorf("expected a number, got %q", text)
		}
		*number = flexible(parsed)
		return nil
	}
	var parsed float64
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return fmt.Errorf("expected a number")
	}
	*number = flexible(parsed)
	return nil
}

func normalizeArguments(text string) (json.RawMessage, string) {
	if strings.TrimSpace(text) == "" {
		return json.RawMessage("{}"), ""
	}
	raw := json.RawMessage(text)
	if !json.Valid(raw) {
		raw = json.RawMessage(repairJSON(text))
	}
	if !json.Valid(raw) {
		var probe any
		parseError := json.Unmarshal([]byte(text), &probe)
		return nil, fmt.Sprintf("%v\n\nReceived arguments:\n%s", parseError, text)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
		return nil, "Tool arguments must be a JSON object"
	}
	return raw, ""
}

func repairJSON(text string) string {
	var repaired strings.Builder
	inString := false
	for index := 0; index < len(text); index++ {
		character := text[index]
		switch {
		case character == '"' && !escapedAt(text, index):
			inString = !inString
			repaired.WriteByte(character)
		case inString && character == '\\' && !validEscapeAfter(text, index):
			repaired.WriteString(`\\`)
		case inString && character < 0x20:
			repaired.WriteString(controlEscape(character))
		default:
			repaired.WriteByte(character)
		}
	}
	return repaired.String()
}

func escapedAt(text string, index int) bool {
	backslashes := 0
	for position := index - 1; position >= 0 && text[position] == '\\'; position-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func validEscapeAfter(text string, index int) bool {
	if index+1 >= len(text) {
		return false
	}
	return strings.IndexByte(`"\/bfnrtu`, text[index+1]) >= 0
}

func controlEscape(character byte) string {
	switch character {
	case '\n':
		return `\n`
	case '\r':
		return `\r`
	case '\t':
		return `\t`
	}
	return fmt.Sprintf(`\u%04x`, character)
}

func decodeArguments(toolName string, raw json.RawMessage, target any, required ...string) string {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return validationProblem(toolName, []string{"root: must be object"}, raw)
	}
	var missing []string
	for _, name := range required {
		if value, present := fields[name]; !present || string(value) == "null" {
			missing = append(missing, fmt.Sprintf("%s: must have required property '%s'", name, name))
		}
	}
	if len(missing) > 0 {
		return validationProblem(toolName, missing, raw)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return validationProblem(toolName, []string{"root: " + err.Error()}, raw)
	}
	return ""
}

func validationProblem(toolName string, problems []string, raw json.RawMessage) string {
	var pretty bytes.Buffer
	if json.Indent(&pretty, raw, "", "  ") != nil {
		pretty.Write(raw)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Validation failed for tool %q:\n", toolName)
	for _, problem := range problems {
		fmt.Fprintf(&text, "  - %s\n", problem)
	}
	fmt.Fprintf(&text, "\nReceived arguments:\n%s", pretty.String())
	return text.String()
}
