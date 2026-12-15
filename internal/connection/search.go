package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxFoundTools            = 8
	maxFoundDescription      = 300
	maxFoundResultCharacters = 20000
	toolSeparator            = "__"
)

type foundTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	NeedsOK     bool            `json:"asksUserFirst,omitempty"`
}

type scoredTool struct {
	tool       store.ConnectionTool
	connection store.Connection
	score      int
}

func (service *Service) FindTools(ctx context.Context, botID string, query string) (string, error) {
	connections, err := service.options.Store.BotConnections(ctx, botID)
	if err != nil {
		return "", err
	}
	if len(connections) == 0 {
		return "You have no connections yet. To use an outside service, find its MCP server URL (on the vendor's own docs) and call propose_connection.", nil
	}
	tools, err := service.options.Store.BotConnectionTools(ctx, botID)
	if err != nil {
		return "", err
	}
	matches := rankTools(tools, connectionsByID(connections), searchWords(query))
	if len(matches) == 0 {
		return fmt.Sprintf("No tool matches %q in your connections (%s). Try other words, or propose a new connection.", query, connectionNames(connections)), nil
	}
	return foundToolsText(matches)
}

func foundToolsText(matches []scoredTool) (string, error) {
	var builder strings.Builder
	builder.WriteString("Call one with use_tool(name, arguments). Tools marked asksUserFirst show the user an approval card first.\n")
	for _, match := range matches {
		encoded, err := json.Marshal(foundTool{
			Name:        match.connection.Name + toolSeparator + match.tool.Name,
			Description: shortened(match.tool.Description, maxFoundDescription),
			InputSchema: json.RawMessage(match.tool.InputSchema),
			NeedsOK:     match.tool.Rule == string(api.ToolAsk),
		})
		if err != nil {
			return "", err
		}
		if builder.Len()+len(encoded) > maxFoundResultCharacters {
			builder.WriteString("(more tools matched; search with more exact words to see them)\n")
			break
		}
		builder.Write(encoded)
		builder.WriteString("\n")
	}
	return builder.String(), nil
}

func shortened(text string, limit int) string {
	text = strings.TrimSpace(text)
	if paragraph, _, found := strings.Cut(text, "\n\n"); found {
		text = paragraph
	}
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}

func connectionsByID(connections []store.Connection) map[string]store.Connection {
	byID := map[string]store.Connection{}
	for _, connection := range connections {
		byID[connection.ID] = connection
	}
	return byID
}

func connectionNames(connections []store.Connection) string {
	names := make([]string, 0, len(connections))
	for _, connection := range connections {
		names = append(names, connection.Name)
	}
	return strings.Join(names, ", ")
}

func searchWords(query string) []string {
	return strings.FieldsFunc(strings.ToLower(query), func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
}

func rankTools(tools []store.ConnectionTool, connections map[string]store.Connection, words []string) []scoredTool {
	scored := []scoredTool{}
	for _, tool := range tools {
		connection, granted := connections[tool.ConnectionID]
		if !granted || tool.Rule == string(api.ToolBlock) || connection.Status != string(api.ConnectionConnected) {
			continue
		}
		if score := toolScore(tool, connection, words); score > 0 {
			scored = append(scored, scoredTool{tool: tool, connection: connection, score: score})
		}
	}
	sort.SliceStable(scored, func(left int, right int) bool { return scored[left].score > scored[right].score })
	if len(scored) > maxFoundTools {
		scored = scored[:maxFoundTools]
	}
	return scored
}

func toolScore(tool store.ConnectionTool, connection store.Connection, words []string) int {
	name := strings.ToLower(tool.Name)
	title := strings.ToLower(tool.Title)
	description := strings.ToLower(tool.Description)
	owner := strings.ToLower(connection.Name + " " + connection.Title)
	score := 0
	for _, word := range words {
		switch {
		case strings.Contains(name, word):
			score += 3
		case strings.Contains(title, word):
			score += 2
		case strings.Contains(description, word):
			score++
		}
		if strings.Contains(owner, word) {
			score++
		}
	}
	return score
}
