package miko

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

const (
	imageOmitted     = "(image omitted: model does not support images)"
	emptyToolOutput  = "(no tool output)"
	toolImagesHeader = "Attached image(s) from tool result:"
	noResultProvided = "No result provided"
	nullContent      = "null"
)

func requestMessages(system string, history []chatMessage, acceptsImages bool) []chatMessage {
	messages := []chatMessage{systemMessage(system)}
	answered := answeredCalls(history)
	for _, message := range history {
		outgoing := outgoingMessage(message, acceptsImages)
		messages = append(messages, outgoing)
		if message.Role == roleAssistant {
			messages = append(messages, missingResults(message, answered)...)
		}
	}
	return messages
}

func outgoingMessage(message chatMessage, acceptsImages bool) chatMessage {
	outgoing := chatMessage{Role: message.Role, ToolCalls: message.ToolCalls, ToolCallID: message.ToolCallID}
	switch message.Role {
	case roleAssistant:
		outgoing.Content = assistantContent(message.text())
	case roleTool:
		text := message.text()
		if strings.TrimSpace(text) == "" {
			text = emptyToolOutput
		}
		outgoing.Content = textContent(validUTF8(text))
	default:
		outgoing.Content = userContent(message.Content, acceptsImages)
	}
	return outgoing
}

func assistantContent(text string) json.RawMessage {
	if strings.TrimSpace(text) == "" {
		return json.RawMessage(nullContent)
	}
	return textContent(validUTF8(text))
}

func userContent(content json.RawMessage, acceptsImages bool) json.RawMessage {
	var parts []contentPart
	if json.Unmarshal(content, &parts) != nil {
		var text string
		json.Unmarshal(content, &text)
		return textContent(validUTF8(text))
	}
	kept := make([]contentPart, 0, len(parts))
	for _, part := range parts {
		switch {
		case part.Type == "image_url" && !acceptsImages:
			kept = append(kept, contentPart{Type: "text", Text: imageOmitted})
		case part.Type == "text" && part.Text == "":
		case part.Type == "text":
			kept = append(kept, contentPart{Type: "text", Text: validUTF8(part.Text)})
		default:
			kept = append(kept, part)
		}
	}
	return partsContent(kept)
}

func answeredCalls(history []chatMessage) map[string]bool {
	answered := map[string]bool{}
	for _, message := range history {
		if message.Role == roleTool {
			answered[message.ToolCallID] = true
		}
	}
	return answered
}

func missingResults(message chatMessage, answered map[string]bool) []chatMessage {
	var results []chatMessage
	for _, call := range message.ToolCalls {
		if !answered[call.ID] {
			results = append(results, toolResultMessage(call.ID, noResultProvided))
		}
	}
	return results
}

func validUTF8(text string) string {
	if utf8.ValidString(text) {
		return text
	}
	return strings.ToValidUTF8(text, "\uFFFD")
}
