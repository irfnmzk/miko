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
    "message": {"type": "string", "description": "What you want, in plain words. Up to 8000 characters. Name file paths instead of pasting files."},
    "intent": {"type": "string", "enum": ["request", "update", "reply"], "description": "request (default): you need an answer; their reply comes back to you as a new message. update: you are only telling them; nothing comes back. reply: your answer to the bot whose request you are handling now, sent once."}
  },
  "required": ["bot", "message"]
}`)

func messageBotTool() mcp.Tool {
	return mcp.Tool{
		Name:        "message_bot",
		Description: "Send a direct message to another bot working for this user, outside any group. Use it for a question, a request or a result another bot needs, not for every step. In a group chat, @mention the bot in your message instead.",
		InputSchema: messageBotSchema,
	}
}

func (box toolbox) callMessageBot(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Bot     string `json:"bot"`
		Message string `json:"message"`
		Intent  string `json:"intent"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with bot and message")
	}
	return box.service.SendBotMessage(ctx, box.botID, input.Bot, input.Message, input.Intent)
}
