package bot

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/irfnmzk/miko/internal/mcp"
)

var messageBotSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "bot": {"type": "string", "description": "The other bot's name, as in your teammates list."},
    "message": {"type": "string", "description": "The message, in plain words, up to 8000 characters. Name file paths instead of pasting files."}
  },
  "required": ["bot", "message"]
}`)

func messageBotTool() mcp.Tool {
	return mcp.Tool{
		Name:        "message_bot",
		Description: "Send a direct message to another bot working for this user. It wakes that bot in its own chat; it answers you, if it does, with message_bot too.",
		InputSchema: messageBotSchema,
	}
}

func (box toolbox) callMessageBot(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Bot     string `json:"bot"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with bot and message")
	}
	return box.service.SendBotMessage(ctx, box.botID, input.Bot, input.Message)
}
