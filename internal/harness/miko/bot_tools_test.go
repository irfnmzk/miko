package miko

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

type toolServerRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}

func TestConnectBotToolsRetriesAClosedToolsListResponse(t *testing.T) {
	var mutex sync.Mutex
	listCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var incoming toolServerRequest
		if err := json.NewDecoder(request.Body).Decode(&incoming); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		writer.Header().Set("Content-Type", "application/json")
		switch incoming.Method {
		case "server/discover":
			json.NewEncoder(writer).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(incoming.ID), "error": map[string]any{"code": -32601, "message": "method not found"}})
		case "initialize":
			json.NewEncoder(writer).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(incoming.ID), "result": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "tools", "version": "1.0.0"}}})
		case "notifications/initialized":
			writer.WriteHeader(http.StatusAccepted)
		case "tools/list":
			mutex.Lock()
			listCalls++
			attempt := listCalls
			mutex.Unlock()
			if attempt == 1 {
				return
			}
			json.NewEncoder(writer).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(incoming.ID), "result": map[string]any{"tools": []any{}}})
		default:
			t.Fatalf("unexpected MCP method %q", incoming.Method)
		}
	}))
	defer server.Close()

	tools, err := connectBotTools(context.Background(), []harness.ToolServer{{Name: "tools", URL: server.URL}})
	if err != nil {
		t.Fatalf("connect bot tools: %v", err)
	}
	defer tools.close()

	mutex.Lock()
	defer mutex.Unlock()
	if listCalls != 2 {
		t.Fatalf("tools/list calls = %d, want 2", listCalls)
	}
}

func TestConnectBotToolsDoesNotRetryOnceTheContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mutex sync.Mutex
	initializeCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		var incoming toolServerRequest
		if err := json.NewDecoder(request.Body).Decode(&incoming); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		writer.Header().Set("Content-Type", "application/json")
		switch incoming.Method {
		case "server/discover":
			json.NewEncoder(writer).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(incoming.ID), "error": map[string]any{"code": -32601, "message": "method not found"}})
		case "initialize":
			mutex.Lock()
			initializeCalls++
			mutex.Unlock()
			json.NewEncoder(writer).Encode(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(incoming.ID), "result": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "tools", "version": "1.0.0"}}})
		case "notifications/initialized":
			writer.WriteHeader(http.StatusAccepted)
		case "tools/list":
			cancel()
		case "notifications/cancelled":
			writer.WriteHeader(http.StatusAccepted)
		default:
			t.Errorf("unexpected MCP method %q", incoming.Method)
		}
	}))
	defer server.Close()

	tools, err := connectBotTools(ctx, []harness.ToolServer{{Name: "tools", URL: server.URL}})
	if err == nil {
		tools.close()
		t.Fatal("expected connecting with a canceled context to fail")
	}
	if !strings.HasPrefix(err.Error(), "list tools of tools") {
		t.Fatalf("expected the first attempt's error, got %v", err)
	}

	mutex.Lock()
	defer mutex.Unlock()
	if initializeCalls != 1 {
		t.Fatalf("initialize calls = %d, want 1", initializeCalls)
	}
}
