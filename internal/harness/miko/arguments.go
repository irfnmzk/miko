package miko

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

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
