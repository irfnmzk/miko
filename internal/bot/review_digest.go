package bot

import (
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
)

const (
	digestVerbatimMessages = 24
	digestMessageChars     = 1500
	digestOlderChars       = 200
	digestCharLimit        = 24 << 10
)

func reviewDigest(items []api.Item, after time.Time) string {
	lines := []string{}
	verbatimFrom := verbatimStart(items, after)
	for index, item := range items {
		if !isAfter(item, after) {
			continue
		}
		limit := digestOlderChars
		if index >= verbatimFrom {
			limit = digestMessageChars
		}
		if line := digestLine(item, limit); line != "" {
			lines = append(lines, line)
		}
	}
	return trimToLimit(lines)
}

func isAfter(item api.Item, after time.Time) bool {
	created, err := time.Parse(time.RFC3339Nano, item.CreatedAt)
	return err != nil || created.After(after)
}

func verbatimStart(items []api.Item, after time.Time) int {
	messages := 0
	for index := len(items) - 1; index >= 0; index-- {
		if !isAfter(items[index], after) {
			return index + 1
		}
		if items[index].Kind == api.ItemMessage {
			messages++
		}
		if messages == digestVerbatimMessages {
			return index
		}
	}
	return 0
}

func digestLine(item api.Item, limit int) string {
	switch item.Kind {
	case api.ItemMessage:
		speaker := "You"
		if item.Role == "user" {
			speaker = "User"
		}
		if item.Routine != "" {
			speaker = "You (routine " + item.Routine + ")"
		}
		if item.Watcher != "" {
			speaker = "You (watcher " + item.Watcher + ")"
		}
		return fmt.Sprintf("%s: %s", speaker, shorten(item.Text, limit))
	case api.ItemOrigin:
		group := "a group"
		if item.Origin != nil {
			group = item.Origin.GroupName
		}
		return fmt.Sprintf("In group %s: %s", group, shorten(item.Text, limit))
	case api.ItemToolCall:
		if item.ToolCall == nil {
			return ""
		}
		return "  (tool) " + shorten(item.ToolCall.Title, digestOlderChars)
	case api.ItemBotMessage:
		return botMessageLine(item, limit)
	case api.ItemApproval, api.ItemQuestion, api.ItemSignIn:
		return cardLine(item)
	case api.ItemError:
		return "  (error) " + shorten(item.Text, digestOlderChars)
	}
	return ""
}

func botMessageLine(item api.Item, limit int) string {
	if item.BotMessage == nil {
		return ""
	}
	label := map[api.BotMessageDirection]string{
		api.BotMessageSent:     "You messaged another bot",
		api.BotMessageReceived: "Another bot messaged you",
		api.BotMessageReply:    "Another bot answered you",
		api.BotMessageAnswered: "You answered another bot",
	}[item.BotMessage.Direction]
	if label == "" {
		return ""
	}
	return label + ": " + shorten(item.Text, limit)
}

func cardLine(item api.Item) string {
	if item.Card == nil {
		return ""
	}
	answer := item.Card.Answer
	if answer == "" {
		answer = string(item.Card.State)
	}
	return fmt.Sprintf("You asked: %s → user: %s", shorten(item.Text, digestOlderChars), answer)
}

func trimToLimit(lines []string) string {
	total := 0
	start := len(lines)
	for start > 0 {
		size := len(lines[start-1]) + 1
		if total+size > digestCharLimit {
			break
		}
		total += size
		start--
	}
	if start == len(lines) {
		return ""
	}
	digest := strings.Join(lines[start:], "\n")
	if start > 0 {
		digest = fmt.Sprintf("(%d older lines left out)\n", start) + digest
	}
	return digest
}
