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
    "message": {"type": "string", "description": "The message, in plain words, up to 8000 characters. Name file paths instead of pasting files."},
    "needs_answer": {"type": "boolean", "description": "true when you need the other bot to answer (a question or a request); false for news, results, thanks or confirmations, which get no answer."}
  },
  "required": ["bot", "message"]
}`)

func messageBotTool() mcp.Tool {
	return mcp.Tool{
		Name:        "message_bot",
		Description: "Send a direct message to another bot working for this user. It wakes that bot in its own chat. Set needs_answer when you need a reply; never send thanks or acknowledgements on their own.",
		InputSchema: messageBotSchema,
	}
}

func (box toolbox) callMessageBot(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Bot         string `json:"bot"`
		Message     string `json:"message"`
		NeedsAnswer bool   `json:"needs_answer"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with bot and message")
	}
	return box.service.SendBotMessage(ctx, outgoing{
		fromBotID:   box.botID,
		name:        input.Bot,
		text:        input.Message,
		needsAnswer: input.NeedsAnswer,
	})
}
