package connection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Result struct {
	Text      string
	Image     []byte
	ImageType string
}

type Outcome struct {
	Result        Result
	NeedsApproval bool
	Approval      string
	Icon          string
}

type resolvedTool struct {
	connection store.Connection
	tool       store.ConnectionTool
}

func (service *Service) UseTool(ctx context.Context, botID string, name string, arguments json.RawMessage, guest bool) (Outcome, error) {
	resolved, err := service.resolveTool(ctx, botID, name)
	if err != nil {
		return Outcome{}, err
	}
	rule := api.ToolRule(resolved.tool.Rule)
	if rule == api.ToolBlock {
		return Outcome{}, fmt.Errorf("the user blocked %s; do not try it again", name)
	}
	if rule == api.ToolAsk || guest {
		return Outcome{NeedsApproval: true, Approval: approvalText(resolved), Icon: resolved.connection.Icon}, nil
	}
	result, err := service.call(ctx, resolved, arguments)
	return Outcome{Result: result}, err
}

func (service *Service) ReadForWatcher(ctx context.Context, botID string, name string, arguments json.RawMessage) (string, error) {
	resolved, err := service.resolveTool(ctx, botID, name)
	if err != nil {
		return "", err
	}
	if api.ToolRule(resolved.tool.Rule) != api.ToolAllow {
		return "", fmt.Errorf("watchers can only call tools that run without asking the user; %s does not", name)
	}
	result, err := service.call(ctx, resolved, arguments)
	return result.Text, err
}

func approvalText(resolved resolvedTool) string {
	label := resolved.tool.Title
	if label == "" {
		label = resolved.tool.Name
	}
	text := resolved.connection.Title + ": " + label
	if runes := []rune(text); len(runes) > 120 {
		text = string(runes[:119]) + "…"
	}
	return text
}

func (service *Service) AlwaysAllow(ctx context.Context, botID string, name string) error {
	resolved, err := service.resolveTool(ctx, botID, name)
	if err != nil {
		return err
	}
	if resolved.tool.Rule != string(api.ToolAsk) {
		return nil
	}
	if err := service.options.Store.SetConnectionToolRule(ctx, resolved.connection.ID, resolved.tool.Name, string(api.ToolAllow)); err != nil {
		return err
	}
	service.publishConnections()
	return nil
}

func (service *Service) RunApproved(ctx context.Context, botID string, name string, arguments json.RawMessage) string {
	resolved, err := service.resolveTool(ctx, botID, name)
	if err != nil {
		return "It failed: " + err.Error()
	}
	if resolved.tool.Rule == string(api.ToolBlock) {
		return "It did not run: the user blocked this tool since."
	}
	result, err := service.call(ctx, resolved, arguments)
	if err != nil {
		return "It failed: " + err.Error()
	}
	return result.Text
}

func (service *Service) resolveTool(ctx context.Context, botID string, name string) (resolvedTool, error) {
	connectionName, toolName, found := strings.Cut(name, toolSeparator)
	if !found {
		return resolvedTool{}, fmt.Errorf("%s is not a connection tool; names look like connection__tool, from find_tools", name)
	}
	ownerID, err := service.ownerOfBot(ctx, botID)
	if err != nil {
		return resolvedTool{}, err
	}
	connection, err := service.options.Store.ConnectionByName(ctx, ownerID, connectionName)
	if errors.Is(err, store.ErrNotFound) {
		return resolvedTool{}, fmt.Errorf("you have no connection named %s", connectionName)
	}
	if err != nil {
		return resolvedTool{}, err
	}
	granted, err := service.options.Store.HasConnection(ctx, botID, connection.ID)
	if err != nil {
		return resolvedTool{}, err
	}
	if !granted {
		return resolvedTool{}, fmt.Errorf("you have no access to %s; call propose_connection with its URL to ask the user", connectionName)
	}
	if connection.Status == string(api.ConnectionNeedsSignIn) {
		return resolvedTool{}, fmt.Errorf("%s needs the user to sign in again in Settings, Connections; tell them", connection.Title)
	}
	tools, err := service.options.Store.ConnectionTools(ctx, connection.ID)
	if err != nil {
		return resolvedTool{}, err
	}
	for _, tool := range tools {
		if tool.Name == toolName {
			return resolvedTool{connection: connection, tool: tool}, nil
		}
	}
	go service.resync(connection.ID)
	return resolvedTool{}, fmt.Errorf("%s has no tool %s; search again with find_tools", connectionName, toolName)
}

func (service *Service) call(ctx context.Context, resolved resolvedTool, arguments json.RawMessage) (Result, error) {
	var parsed map[string]any
	if len(arguments) > 0 && string(arguments) != "null" {
		if err := json.Unmarshal(arguments, &parsed); err != nil {
			return Result{}, errors.New("arguments must be a JSON object")
		}
	}
	result, err := service.callOnce(ctx, resolved.connection, resolved.tool.Name, parsed)
	if err != nil && isSessionGone(err) {
		result, err = service.callOnce(ctx, resolved.connection, resolved.tool.Name, parsed)
	}
	if err != nil {
		if errors.Is(err, errNeedsSignIn) {
			return Result{}, fmt.Errorf("%s needs the user to sign in again in Settings, Connections; tell them", resolved.connection.Title)
		}
		return Result{}, fmt.Errorf("%s did not answer: %w", resolved.connection.Title, err)
	}
	return toResult(result)
}

func (service *Service) callOnce(ctx context.Context, connection store.Connection, tool string, arguments map[string]any) (*mcp.CallToolResult, error) {
	session, err := service.pool.session(ctx, connection)
	if err != nil {
		return nil, err
	}
	callContext, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	result, err := session.CallTool(callContext, &mcp.CallToolParams{Name: tool, Arguments: arguments})
	if err != nil && isSessionGone(err) {
		service.pool.drop(connection.ID, session)
	}
	return result, err
}

func toResult(called *mcp.CallToolResult) (Result, error) {
	var text strings.Builder
	result := Result{}
	for _, content := range called.Content {
		switch typed := content.(type) {
		case *mcp.TextContent:
			appendCapped(&text, typed.Text)
		case *mcp.ImageContent:
			if result.Image == nil {
				result.Image, result.ImageType = typed.Data, typed.MIMEType
			}
		default:
			if encoded, err := json.Marshal(content); err == nil {
				appendCapped(&text, string(encoded))
			}
		}
	}
	if text.Len() == 0 && called.StructuredContent != nil {
		if encoded, err := json.Marshal(called.StructuredContent); err == nil {
			appendCapped(&text, string(encoded))
		}
	}
	result.Text = text.String()
	if called.IsError {
		return Result{}, errors.New(result.Text)
	}
	return result, nil
}

func appendCapped(builder *strings.Builder, text string) {
	room := maxResultBytes - builder.Len()
	if room <= 0 {
		return
	}
	if builder.Len() > 0 {
		builder.WriteString("\n")
		room--
	}
	if len(text) > room {
		text = text[:room] + "\n[cut: the result was longer than 1 MB]"
	}
	builder.WriteString(text)
}

func (service *Service) Summary(ctx context.Context, botID string) string {
	connections, err := service.options.Store.BotConnections(ctx, botID)
	if err != nil || len(connections) == 0 {
		return ""
	}
	var builder strings.Builder
	for _, connection := range connections {
		tools, _ := service.options.Store.ConnectionTools(ctx, connection.ID)
		status := fmt.Sprintf("%d tools", len(tools))
		if connection.Status != string(api.ConnectionConnected) {
			status = "needs the user to sign in again"
		}
		fmt.Fprintf(&builder, "- %s (%s, %s): %s\n", connection.Name, connection.Title, domainOf(connection.URL), status)
	}
	return builder.String()
}
