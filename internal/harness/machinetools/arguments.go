package machinetools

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
