package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	latestProtocolVersion = "2025-06-18"
	maxRequestBytes       = 1 << 20
	streamAfter           = 10 * time.Second
	progressEvery         = 30 * time.Second
	progressMessage       = "Still working"
)

var supportedProtocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

var ErrUnknownTool = errors.New("unknown tool")

type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type Result struct {
	Text      string
	Image     []byte
	ImageType string
}

func TextResult(text string) Result {
	return Result{Text: text}
}

type Toolbox interface {
	Tools() []Tool
	Call(ctx context.Context, name string, arguments json.RawMessage) (Result, error)
}

type Resolver func(token string) (Toolbox, bool)

type Server struct {
	name          string
	resolve       Resolver
	streamAfter   time.Duration
	progressEvery time.Duration
}

func NewServer(name string, resolve Resolver) *Server {
	return &Server{name: name, resolve: resolve, streamAfter: streamAfter, progressEvery: progressEvery}
}

type request struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *responseError  `json:"error,omitempty"`
}

type responseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (server *Server) ServeHTTP(writer http.ResponseWriter, httpRequest *http.Request) {
	toolbox, authorized := server.resolve(bearerToken(httpRequest))
	if !authorized {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}
	if httpRequest.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		http.Error(writer, "this server only answers POST", http.StatusMethodNotAllowed)
		return
	}
	var incoming request
	if err := json.NewDecoder(http.MaxBytesReader(writer, httpRequest.Body, maxRequestBytes)).Decode(&incoming); err != nil {
		writeResponse(writer, "", response{Version: "2.0", ID: json.RawMessage("null"), Error: &responseError{Code: -32700, Message: "parse error"}})
		return
	}
	if len(incoming.ID) == 0 {
		writer.WriteHeader(http.StatusAccepted)
		return
	}
	if token, found := progressToken(incoming); found && acceptsStream(httpRequest) {
		server.answerWithProgress(writer, httpRequest.Context(), toolbox, incoming, token)
		return
	}
	result, failure := server.handle(httpRequest.Context(), toolbox, incoming)
	writeResponse(writer, incoming.Method, response{Version: "2.0", ID: incoming.ID, Result: result, Error: failure})
}

func (server *Server) handle(ctx context.Context, toolbox Toolbox, incoming request) (any, *responseError) {
	switch incoming.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(incoming.Params, &params)
		version := latestProtocolVersion
		if slices.Contains(supportedProtocolVersions, params.ProtocolVersion) {
			version = params.ProtocolVersion
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": server.name, "version": "0.1.0"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolbox.Tools()}, nil
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(incoming.Params, &params); err != nil {
			return nil, &responseError{Code: -32602, Message: "invalid params"}
		}
		result, err := toolbox.Call(ctx, params.Name, params.Arguments)
		if errors.Is(err, ErrUnknownTool) {
			return nil, &responseError{Code: -32602, Message: "unknown tool " + params.Name}
		}
		if err != nil {
			return toolResult(TextResult(err.Error()), true), nil
		}
		return toolResult(result, false), nil
	}
	return nil, &responseError{Code: -32601, Message: "method not found: " + incoming.Method}
}

func toolResult(result Result, isError bool) map[string]any {
	content := []map[string]any{{"type": "text", "text": result.Text}}
	if len(result.Image) > 0 {
		content = append(content, map[string]any{
			"type":     "image",
			"data":     base64.StdEncoding.EncodeToString(result.Image),
			"mimeType": result.ImageType,
		})
	}
	return map[string]any{"content": content, "isError": isError}
}

func writeResponse(writer http.ResponseWriter, method string, outgoing response) {
	writer.Header().Set("Content-Type", "application/json")
	writer.Write(responseBody(method, outgoing))
}

func encodeResponse(outgoing response) ([]byte, error) {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(outgoing); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

func internalErrorResponse(id json.RawMessage) []byte {
	body, err := encodeResponse(response{Version: "2.0", ID: id, Error: &responseError{Code: -32603, Message: "internal error"}})
	if err != nil {
		return []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"internal error"}}` + "\n")
	}
	return body
}

func bearerToken(httpRequest *http.Request) string {
	value := httpRequest.Header.Get("Authorization")
	token, found := strings.CutPrefix(value, "Bearer ")
	if !found {
		return ""
	}
	return strings.TrimSpace(token)
}
