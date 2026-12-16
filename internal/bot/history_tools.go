package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	searchHits         = 10
	maxSearchWords     = 6
	excerptBefore      = 80
	excerptAfter       = 200
	defaultAround      = 4
	maxAround          = 10
	readMessageBytes   = 2000
	readTotalBytes     = 12000
	historyTimeLayout  = "Mon 2 Jan 2006 15:04"
	noMatchesAnswer    = "No earlier messages match. Try other or fewer words."
	historyUnavailable = "your chat history is not available"
)

var searchHistorySchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "query": {"type": "string", "description": "Words to look for; a message matches when it contains every word, ignoring case. Use a few distinctive words, such as nas disk or invoice march."}
  },
  "required": ["query"]
}`)

var readHistorySchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "message": {"type": "string", "description": "A message id from search_history."},
    "around": {"type": "integer", "description": "How many messages to read before and after it, 1 to 10 (default 4)."}
  },
  "required": ["message"]
}`)

func historyTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "search_history", Description: "Search your earlier messages with the user in this chat, including routine results, newest first. Use it when the user refers to something from before that you do not see in the conversation.", InputSchema: searchHistorySchema},
		{Name: "read_history", Description: "Read the messages around one search_history result, to see the whole exchange.", InputSchema: readHistorySchema},
	}
}

func (box toolbox) searchHistory(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Query string `json:"query"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a query string")
	}
	words := strings.Fields(input.Query)
	if len(words) == 0 {
		return "", errors.New("the query is empty")
	}
	if len(words) > maxSearchWords {
		words = words[:maxSearchWords]
	}
	chatID, err := box.chatSessionID(ctx)
	if err != nil {
		return "", err
	}
	found, err := box.service.options.Store.SearchMessages(ctx, chatID, words, searchHits)
	if err != nil {
		return "", err
	}
	if len(found) == 0 {
		return noMatchesAnswer, nil
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "%s, newest first:\n", countMessages(len(found)))
	for _, item := range found {
		fmt.Fprintf(&builder, "- id %s · %s · %s: %s\n", item.ID, historyTime(item), speakerOf(item), excerpt(item.Text, words[0]))
	}
	return builder.String(), nil
}

func (box toolbox) readHistory(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Message string `json:"message"`
		Around  int    `json:"around"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a message id")
	}
	around := input.Around
	if around <= 0 {
		around = defaultAround
	}
	around = min(around, maxAround)
	chatID, err := box.chatSessionID(ctx)
	if err != nil {
		return "", err
	}
	messages, err := box.service.options.Store.MessagesAround(ctx, chatID, strings.TrimSpace(input.Message), around, around)
	if errors.Is(err, store.ErrNotFound) {
		return "", errors.New("no message with that id in your chat; use an id from search_history")
	}
	if err != nil {
		return "", err
	}
	return formatMessages(messages, input.Message), nil
}

func (box toolbox) chatSessionID(ctx context.Context) (string, error) {
	record, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", errors.New(historyUnavailable)
	}
	return record.SessionID, nil
}

func formatMessages(messages []store.Item, focusID string) string {
	var builder strings.Builder
	for _, item := range messages {
		marker := ""
		if item.ID == strings.TrimSpace(focusID) {
			marker = " (the one you looked up)"
		}
		entry := fmt.Sprintf("[%s · %s%s]\n%s\n\n", historyTime(item), speakerOf(item), marker, shortenText(item.Text, readMessageBytes))
		if builder.Len()+len(entry) > readTotalBytes {
			builder.WriteString("(more messages left out; read around a nearer message)\n")
			break
		}
		builder.WriteString(entry)
	}
	return builder.String()
}

func historyTime(item store.Item) string {
	return item.CreatedAt.In(time.Local).Format(historyTimeLayout)
}

func speakerOf(item store.Item) string {
	if item.Role == store.RoleUser {
		return "user"
	}
	var payload struct {
		Routine string `json:"routine"`
		Watcher string `json:"watcher"`
	}
	json.Unmarshal([]byte(item.Payload), &payload)
	if payload.Routine != "" {
		return "you (routine " + payload.Routine + ")"
	}
	if payload.Watcher != "" {
		return "you (watcher " + payload.Watcher + ")"
	}
	return "you"
}

func excerpt(text string, word string) string {
	flat := strings.Join(strings.Fields(text), " ")
	position := strings.Index(strings.ToLower(flat), strings.ToLower(word))
	if position < 0 {
		return shortenText(flat, excerptAfter)
	}
	start := max(0, position-excerptBefore)
	end := min(len(flat), position+excerptAfter)
	for start > 0 && !isRuneStart(flat[start]) {
		start--
	}
	for end < len(flat) && !isRuneStart(flat[end]) {
		end++
	}
	snippet := flat[start:end]
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(flat) {
		snippet += "…"
	}
	return snippet
}

func shortenText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && !isRuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "…"
}

func isRuneStart(value byte) bool {
	return value&0xC0 != 0x80
}

func countMessages(count int) string {
	if count == 1 {
		return "1 message"
	}
	return fmt.Sprintf("%d messages", count)
}
