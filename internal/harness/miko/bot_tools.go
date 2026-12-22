package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/irfnmzk/miko/internal/harness"
)

type botTools struct {
	sessions []*mcp.ClientSession
	byName   map[string]*mcp.ClientSession
	declared []toolDeclaration
}

type headerTransport struct {
	headers []harness.Header
	inner   http.RoundTripper
}

func (transport headerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	for _, header := range transport.headers {
		request.Header.Set(header.Name, header.Value)
	}
	return transport.inner.RoundTrip(request)
}

func connectBotTools(ctx context.Context, servers []harness.ToolServer) (*botTools, error) {
	tools := &botTools{byName: map[string]*mcp.ClientSession{}}
	for _, server := range servers {
		if err := tools.connect(ctx, server); err != nil {
			tools.close()
			return nil, err
		}
	}
	return tools, nil
}

func (tools *botTools) connect(ctx context.Context, server harness.ToolServer) error {
	session, listed, err := openToolSession(ctx, server)
	if err != nil {
		// A tool server can close its first list request during startup. Reconnect
		// once before reporting the failure to the user.
		session, listed, err = openToolSession(ctx, server)
	}
	if err != nil {
		return err
	}
	tools.sessions = append(tools.sessions, session)
	for _, tool := range listed.Tools {
		if _, taken := tools.byName[tool.Name]; taken || isBuiltInTool(tool.Name) {
			continue
		}
		tools.byName[tool.Name] = session
		tools.declared = append(tools.declared, declareBotTool(tool))
	}
	return nil
}

func openToolSession(ctx context.Context, server harness.ToolServer) (*mcp.ClientSession, *mcp.ListToolsResult, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "miko", Version: "0.1.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint:             server.URL,
		HTTPClient:           &http.Client{Transport: headerTransport{headers: server.Headers, inner: http.DefaultTransport}},
		DisableStandaloneSSE: true,
	}
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to tool server %s: %w", server.Name, err)
	}
	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		session.Close()
		return nil, nil, fmt.Errorf("list tools of %s: %w", server.Name, err)
	}
	return session, listed, nil
}

func declareBotTool(tool *mcp.Tool) toolDeclaration {
	schema, err := json.Marshal(tool.InputSchema)
	if err != nil || string(schema) == "null" {
		schema = []byte(`{"type":"object","properties":{}}`)
	}
	return toolDeclaration{
		Type:     "function",
		Function: functionDeclaration{Name: tool.Name, Description: tool.Description, Parameters: schema},
	}
}

func (tools *botTools) has(name string) bool {
	_, found := tools.byName[name]
	return found
}

func (tools *botTools) call(ctx context.Context, name string, arguments json.RawMessage) toolOutcome {
	session := tools.byName[name]
	var decoded map[string]json.RawMessage
	if len(arguments) > 0 {
		if err := json.Unmarshal(arguments, &decoded); err != nil {
			return failedOutcome(fmt.Sprintf("Arguments for %s are not a JSON object: %v", name, err))
		}
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: decoded})
	if err != nil {
		return failedOutcome(err.Error())
	}
	outcome := toolOutcome{text: resultText(result), failed: result.IsError}
	for _, picture := range resultImages(result) {
		fitted := fitImage(picture)
		if fitted.fits {
			outcome.images = append(outcome.images, fitted.image)
		}
		if fitted.note != "" {
			outcome.text = strings.TrimSpace(outcome.text + "\n" + fitted.note)
		}
	}
	return outcome
}

func resultText(result *mcp.CallToolResult) string {
	var texts []string
	for _, content := range result.Content {
		if text, isText := content.(*mcp.TextContent); isText {
			texts = append(texts, text.Text)
		}
	}
	if len(texts) == 0 && result.StructuredContent != nil {
		encoded, _ := json.Marshal(result.StructuredContent)
		texts = append(texts, string(encoded))
	}
	return strings.Join(texts, "\n")
}

func resultImages(result *mcp.CallToolResult) []harness.Image {
	var images []harness.Image
	for _, content := range result.Content {
		image, isImage := content.(*mcp.ImageContent)
		if !isImage {
			continue
		}
		images = append(images, harness.Image{MimeType: image.MIMEType, Data: image.Data})
	}
	return images
}

func (tools *botTools) close() {
	for _, session := range tools.sessions {
		session.Close()
	}
}
