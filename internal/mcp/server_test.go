package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type echoToolbox struct{}

func (echoToolbox) Tools() []Tool {
	return []Tool{{Name: "echo", Description: "Echo text", InputSchema: json.RawMessage(`{"type":"object"}`)}}
}

func (echoToolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (Result, error) {
	switch name {
	case "fail":
		return Result{}, errors.New("it broke")
	case "look":
		return Result{Text: "the screen", Image: []byte("png bytes"), ImageType: "image/png"}, nil
	case "echo":
		return TextResult(string(arguments)), nil
	}
	return Result{}, ErrUnknownTool
}

func call(t *testing.T, server *Server, token string, body string) (int, map[string]any) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	decoded := map[string]any{}
	json.Unmarshal(recorder.Body.Bytes(), &decoded)
	return recorder.Code, decoded
}

func newTestServer() *Server {
	return NewServer("miko", func(token string) (Toolbox, bool) {
		return echoToolbox{}, token == "secret"
	})
}

func TestAWrongTokenIsRefused(t *testing.T) {
	status, _ := call(t, newTestServer(), "guess", `{"jsonrpc":"2.0","id":1,"method":"ping"}`)

	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", status)
	}
}

func TestInitializeListAndCall(t *testing.T) {
	server := newTestServer()

	_, initialized := call(t, server, "secret", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	notified, _ := call(t, server, "secret", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	_, listed := call(t, server, "secret", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	_, called := call(t, server, "secret", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"hi"}}}`)
	_, failed := call(t, server, "secret", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"fail"}}`)

	if initialized["result"].(map[string]any)["protocolVersion"] != "2025-03-26" {
		t.Fatalf("unexpected initialize %v", initialized)
	}
	if notified != http.StatusAccepted {
		t.Fatalf("expected 202 for a notification, got %d", notified)
	}
	if tools := listed["result"].(map[string]any)["tools"].([]any); len(tools) != 1 {
		t.Fatalf("unexpected tools %v", listed)
	}
	content := called["result"].(map[string]any)["content"].([]any)[0].(map[string]any)
	if content["text"] != `{"text":"hi"}` {
		t.Fatalf("unexpected call result %v", called)
	}
	if failed["result"].(map[string]any)["isError"] != true {
		t.Fatalf("expected an error result, got %v", failed)
	}
}

func TestAToolCanAnswerWithAnImage(t *testing.T) {
	_, called := call(t, newTestServer(), "secret", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"look"}}`)

	content := called["result"].(map[string]any)["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("expected text and image content, got %v", content)
	}
	image := content[1].(map[string]any)
	if image["type"] != "image" || image["mimeType"] != "image/png" || image["data"] != "cG5nIGJ5dGVz" {
		t.Fatalf("unexpected image content %v", image)
	}
}

type brokenSchemaToolbox struct{}

func (brokenSchemaToolbox) Tools() []Tool {
	return []Tool{{Name: "broken", Description: "Has a schema that is not JSON", InputSchema: json.RawMessage(`{"type":`)}}
}

func (brokenSchemaToolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (Result, error) {
	return Result{}, ErrUnknownTool
}

func TestAResponseThatCannotBeEncodedAnswersWithAnInternalError(t *testing.T) {
	server := NewServer("miko", func(token string) (Toolbox, bool) {
		return brokenSchemaToolbox{}, true
	})

	status, listed := call(t, server, "secret", `{"jsonrpc":"2.0","id":7,"method":"tools/list"}`)

	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	failure, found := listed["error"].(map[string]any)
	if !found {
		t.Fatalf("expected an error response, got %v", listed)
	}
	if failure["code"] != float64(-32603) {
		t.Fatalf("expected code -32603, got %v", failure["code"])
	}
	if listed["id"] != float64(7) {
		t.Fatalf("expected id 7, got %v", listed["id"])
	}
	if _, hasResult := listed["result"]; hasResult {
		t.Fatalf("expected no result next to the error, got %v", listed)
	}
}
