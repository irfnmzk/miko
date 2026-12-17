package miko

import (
	"encoding/base64"
	"encoding/json"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	roleSystem    = "system"
	roleUser      = "user"
	roleAssistant = "assistant"
	roleTool      = "tool"
)

type chatMessage struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	Reasoning  *string         `json:"reasoning_content,omitempty"`
	Model      string          `json:"model,omitempty"`
	ToolCalls  []toolCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

type toolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function toolCallFunction `json:"function"`
}

type toolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

func textContent(text string) json.RawMessage {
	encoded, _ := json.Marshal(text)
	return encoded
}

func partsContent(parts []contentPart) json.RawMessage {
	encoded, _ := json.Marshal(parts)
	return encoded
}

func systemMessage(text string) chatMessage {
	return chatMessage{Role: roleSystem, Content: textContent(text)}
}

func userMessage(prompt harness.Prompt) chatMessage {
	if len(prompt.Images) == 0 {
		return chatMessage{Role: roleUser, Content: textContent(prompt.Text)}
	}
	parts := []contentPart{{Type: "text", Text: prompt.Text}}
	for _, image := range prompt.Images {
		parts = append(parts, imagePart(image.MimeType, image.Data))
	}
	return chatMessage{Role: roleUser, Content: partsContent(parts)}
}

func imagePart(mimeType string, data []byte) contentPart {
	url := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
	return contentPart{Type: "image_url", ImageURL: &imageURL{URL: url}}
}

func toolResultMessage(toolCallID string, text string) chatMessage {
	return chatMessage{Role: roleTool, ToolCallID: toolCallID, Content: textContent(text)}
}

func (message chatMessage) reasoning() string {
	if message.Reasoning == nil {
		return ""
	}
	return *message.Reasoning
}

func (message chatMessage) text() string {
	var text string
	if json.Unmarshal(message.Content, &text) == nil {
		return text
	}
	var parts []contentPart
	if json.Unmarshal(message.Content, &parts) != nil {
		return ""
	}
	for _, part := range parts {
		if part.Type == "text" {
			text += part.Text
		}
	}
	return text
}
