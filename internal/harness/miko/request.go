package miko

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/store"
)

const (
	imageOmitted     = "(image omitted: model does not support images)"
	emptyToolOutput  = "(no tool output)"
	toolImagesHeader = "Attached image(s) from tool result:"
	earlierImage     = "(earlier image omitted)"
	imageTurnsKept   = 3
	noResultProvided = "No result provided"
	nullContent      = "null"
)

type outgoingOptions struct {
	acceptsImages bool
	replayFrom    string
}

func replayModel(model store.EndpointModel) string {
	if model.Interleaved == "" {
		return ""
	}
	return model.ModelID
}

func requestMessages(system string, history []chatMessage, options outgoingOptions) []chatMessage {
	messages := []chatMessage{systemMessage(system)}
	answered := answeredCalls(history)
	keepImagesFrom := recentTurnStart(history, imageTurnsKept)
	for index, message := range history {
		outgoing := outgoingMessage(message, options)
		if index < keepImagesFrom {
			outgoing.Content = withoutImages(outgoing.Content)
		}
		messages = append(messages, outgoing)
		if message.Role == roleAssistant {
			messages = append(messages, missingResults(message, answered)...)
		}
	}
	return messages
}

func outgoingMessage(message chatMessage, options outgoingOptions) chatMessage {
	outgoing := chatMessage{Role: message.Role, ToolCalls: message.ToolCalls, ToolCallID: message.ToolCallID}
	switch message.Role {
	case roleAssistant:
		outgoing.Content = assistantContent(message.text())
		outgoing.Reasoning = replayedReasoning(message, options.replayFrom)
	case roleTool:
		text := message.text()
		if strings.TrimSpace(text) == "" {
			text = emptyToolOutput
		}
		outgoing.Content = textContent(validUTF8(text))
	default:
		outgoing.Content = userContent(message.Content, options.acceptsImages)
	}
	return outgoing
}

func replayedReasoning(message chatMessage, replayFrom string) *string {
	if replayFrom == "" {
		return nil
	}
	reasoning := ""
	if message.Model == replayFrom {
		reasoning = validUTF8(message.reasoning())
	}
	return &reasoning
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

func recentTurnStart(history []chatMessage, turns int) int {
	seen := 0
	for index := len(history) - 1; index >= 0; index-- {
		if !isTurnStart(history[index]) {
			continue
		}
		seen++
		if seen == turns {
			return index
		}
	}
	return 0
}

func isTurnStart(message chatMessage) bool {
	return message.Role == roleUser && !strings.HasPrefix(message.text(), toolImagesHeader)
}

func withoutImages(content json.RawMessage) json.RawMessage {
	var parts []contentPart
	if json.Unmarshal(content, &parts) != nil {
		return content
	}
	for index, part := range parts {
		if part.Type == "image_url" {
			parts[index] = contentPart{Type: "text", Text: earlierImage}
		}
	}
	return partsContent(parts)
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
