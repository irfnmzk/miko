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
    "files": {"type": "array", "items": {"type": "string"}, "description": "Optional files on your computer to attach (paths in your home or under /home/miko, up to 25 MB each, at most 10). Every member gets its own copy, even on another computer. Never paste file contents into text."}
  },
  "required": ["chat", "text"]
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
		{Name: "send_to_chat", Description: "Post a message as yourself in one of your group chats. It wakes only the members you mention with @ and their name. Use it to answer in a group, to say you are starting longer work, to ask a question there, to ask another member for something, or to post a result. At most 400 characters and no pages; a task's files stay in the task.", InputSchema: sendToChatSchema},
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
		Chat   string   `json:"chat"`
		Text   string   `json:"text"`
		Files  []string `json:"files"`
		Around string   `json:"around"`
		Query  string   `json:"query"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	groups := box.service.options.Groups
	switch name {
	case "send_to_chat":
		if err := checkGroupPost(input.Text, input.Files); err != nil {
			return "", err
		}
		return groups.SendToChat(ctx, box.botID, input.Chat, input.Text, input.Files)
	default:
		return groups.ReadChat(ctx, box.botID, input.Chat, input.Around, input.Query)
	}
}
