package machinetools

import (
	"encoding/json"
	"strings"
)

func PathOf(arguments json.RawMessage) string {
	var fields struct {
		Path string `json:"path"`
	}
	json.Unmarshal(arguments, &fields)
	return fields.Path
}

func commandOf(arguments json.RawMessage) string {
	var fields struct {
		Command string `json:"command"`
	}
	json.Unmarshal(arguments, &fields)
	return fields.Command
}

func Title(name string, arguments json.RawMessage) string {
	switch name {
	case Read, Edit, Write:
		if target := PathOf(arguments); target != "" {
			return strings.ToUpper(name[:1]) + name[1:] + " " + target
		}
	case Bash:
		if command := commandOf(arguments); command != "" {
			return firstLine(command)
		}
	}
	return name
}

func Input(name string, arguments json.RawMessage, raw string) string {
	if name == Bash {
		if command := commandOf(arguments); command != "" {
			return command
		}
	}
	if len(arguments) == 0 {
		return raw
	}
	return string(arguments)
}

func KindOf(name string) string {
	if tool, found := Find(name); found {
		return tool.Kind
	}
	return "other"
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}
