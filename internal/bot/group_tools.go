package bot

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/irfnmzk/miko/internal/mcp"
)

var sendToChatSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "chat": {"type": "string", "description": "The group chat's name or id."},
    "text": {"type": "string", "description": "The message, short and plain."},
    "files": {"type": "array", "items": {"type": "string"}, "description": "Optional paths of files on your computer to point the group to. Never paste file contents into text."}
  },
  "required": ["chat", "text"]
}`)

var handoffSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "bot": {"type": "string", "description": "Name of the group member who takes the next stage."},
    "message": {"type": "string", "description": "What they should do next, as a complete brief."},
    "files": {"type": "array", "items": {"type": "string"}, "description": "Optional paths of files on your computer they should use."}
  },
  "required": ["bot", "message"]
}`)

var readChatSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "chat": {"type": "string", "description": "The group chat's name or id."},
    "around": {"type": "string", "description": "Optional message id (the [id] in a message line); returns up to 10 messages before and after it. Without it you get the latest messages."},
    "query": {"type": "string", "description": "Optional words to search for; returns the newest matching messages."}
  },
  "required": ["chat"]
}`)

func groupTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "send_to_chat", Description: "Post a message as yourself in one of your group chats. It wakes nobody. Use it to answer in a group, to say you are starting longer work, to ask a question there, or to post a result.", InputSchema: sendToChatSchema},
		{Name: "handoff_to_bot", Description: "Pass the next stage of the current group request to another member of that group. It shows as a hand-off line in the group and starts that bot. Only while working on a message from a group chat.", InputSchema: handoffSchema},
		{Name: "read_chat", Description: "Read older messages of one of your group chats, or search it.", InputSchema: readChatSchema},
	}
}

func (box toolbox) inAnyGroup(ctx context.Context) bool {
	if box.service.options.Groups == nil {
		return false
	}
	return len(box.service.options.Groups.GroupsOf(ctx, box.botID)) > 0
}

func (box toolbox) callGroupTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	if box.service.options.Groups == nil {
		return "", errors.New("group chats are not available")
	}
	var input struct {
		Chat    string   `json:"chat"`
		Text    string   `json:"text"`
		Files   []string `json:"files"`
		Bot     string   `json:"bot"`
		Message string   `json:"message"`
		Around  string   `json:"around"`
		Query   string   `json:"query"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	groups := box.service.options.Groups
	switch name {
	case "send_to_chat":
		return groups.SendToChat(ctx, box.botID, input.Chat, input.Text, input.Files)
	case "handoff_to_bot":
		return groups.Handoff(ctx, box.botID, input.Bot, input.Message, input.Files)
	default:
		return groups.ReadChat(ctx, box.botID, input.Chat, input.Around, input.Query)
	}
}
