package connection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxToolsPerConnection = 250

var writeWords = regexp.MustCompile(`(^|[^a-z])(send|create|delete|remove|update|write|post|edit|move|merge|archive|cancel|pay|transfer|publish|invite|reply|forward|set|add|upload|insert|modify|patch|put|execute|run|invoke)([^a-z]|$)|_and_`)

func (service *Service) syncTools(ctx context.Context, connection store.Connection, session *mcp.ClientSession) error {
	listContext, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	known, err := service.options.Store.ConnectionTools(ctx, connection.ID)
	if err != nil {
		return err
	}
	previous := map[string]store.ConnectionTool{}
	for _, tool := range known {
		previous[tool.Name] = tool
	}
	tools := []store.ConnectionTool{}
	for tool, err := range session.Tools(listContext, nil) {
		if err != nil {
			return fmt.Errorf("list tools of %s: %w", connection.Name, err)
		}
		if len(tools) == maxToolsPerConnection {
			break
		}
		tools = append(tools, indexedTool(connection.ID, tool, previous))
	}
	return service.options.Store.ReplaceConnectionTools(ctx, connection.ID, tools)
}

func indexedTool(connectionID string, tool *mcp.Tool, previous map[string]store.ConnectionTool) store.ConnectionTool {
	schema, err := json.Marshal(tool.InputSchema)
	if err != nil || string(schema) == "null" {
		schema = []byte(`{"type":"object"}`)
	}
	indexed := store.ConnectionTool{
		ConnectionID:    connectionID,
		Name:            tool.Name,
		Title:           toolTitle(tool),
		Description:     tool.Description,
		InputSchema:     string(schema),
		DescriptionHash: descriptionHash(tool),
		WriteLooking:    isWriteLooking(tool),
	}
	indexed.Rule = string(api.ToolAllow)
	if indexed.WriteLooking {
		indexed.Rule = string(api.ToolAsk)
	}
	earlier, seen := previous[tool.Name]
	if !seen {
		return indexed
	}
	indexed.Rule, indexed.Changed = earlier.Rule, earlier.Changed
	if earlier.DescriptionHash != indexed.DescriptionHash {
		indexed.Rule, indexed.Changed = string(api.ToolBlock), true
	}
	return indexed
}

func toolTitle(tool *mcp.Tool) string {
	if tool.Title != "" {
		return tool.Title
	}
	if tool.Annotations != nil {
		return tool.Annotations.Title
	}
	return ""
}

func descriptionHash(tool *mcp.Tool) string {
	digest := sha256.Sum256([]byte(toolTitle(tool) + "\x00" + tool.Description))
	return hex.EncodeToString(digest[:])
}

func isWriteLooking(tool *mcp.Tool) bool {
	if annotations := tool.Annotations; annotations != nil {
		if annotations.ReadOnlyHint {
			return false
		}
		if annotations.DestructiveHint != nil {
			return *annotations.DestructiveHint || writeWords.MatchString(strings.ToLower(tool.Name))
		}
	}
	return writeWords.MatchString(strings.ToLower(tool.Name))
}

func (service *Service) resync(connectionID string) {
	if _, running := service.syncing.LoadOrStore(connectionID, true); running {
		return
	}
	defer service.syncing.Delete(connectionID)
	ctx := context.Background()
	connection, err := service.options.Store.Connection(ctx, connectionID)
	if err != nil {
		return
	}
	session, err := service.pool.session(ctx, connection)
	if err != nil {
		return
	}
	if service.syncTools(ctx, connection, session) == nil {
		service.publishConnections()
	}
}
