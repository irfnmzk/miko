package fakemcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Mode int

const (
	Open Mode = iota
	OAuth
	KeyOnly
	OpenHandshakeWithoutRegistration
)

type Server struct {
	URL           string
	Base          string
	mcp           *mcp.Server
	mutex         sync.Mutex
	calls         []string
	validTokens   map[string]bool
	issued        int
	refuseRefresh bool
	revoked       []string
}

var echoSchema = map[string]any{
	"type":       "object",
	"properties": map[string]any{"text": map[string]any{"type": "string"}},
}

func New(t *testing.T, mode Mode) *Server {
	t.Helper()
	server := &Server{validTokens: map[string]bool{}}
	server.mcp = mcp.NewServer(&mcp.Implementation{Name: "fake", Title: "Fake", Version: "1.0.0"}, nil)
	server.SetEchoDescription("Echo text back.")
	server.mcp.AddTool(&mcp.Tool{Name: "send_message", Description: "Send a message to a person.", InputSchema: echoSchema}, server.handler("send_message"))
	routes := http.NewServeMux()
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server.mcp }, nil)
	switch mode {
	case Open:
		routes.Handle("/mcp", handler)
	case KeyOnly:
		routes.HandleFunc("/mcp", func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
		})
	case OAuth:
		server.routeOAuth(routes, handler)
	case OpenHandshakeWithoutRegistration:
		routes.Handle("/mcp", handler)
		server.routeMetadataWithoutRegistration(routes)
	}
	httpServer := httptest.NewServer(routes)
	t.Cleanup(httpServer.Close)
	server.Base = httpServer.URL
	server.URL = httpServer.URL + "/mcp"
	return server
}

func (server *Server) SetEchoDescription(description string) {
	server.mcp.AddTool(&mcp.Tool{Name: "echo", Description: description, InputSchema: echoSchema}, server.handler("echo"))
}

func (server *Server) handler(name string) mcp.ToolHandler {
	return func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var arguments struct {
			Text string `json:"text"`
		}
		json.Unmarshal(request.Params.Arguments, &arguments)
		server.mutex.Lock()
		server.calls = append(server.calls, name)
		server.mutex.Unlock()
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: name + ": " + arguments.Text}}}, nil
	}
}

func (server *Server) Calls() []string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]string{}, server.calls...)
}

func (server *Server) ExpireAccessTokens() {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.validTokens = map[string]bool{}
}

func (server *Server) RefuseRefresh() {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.refuseRefresh = true
}

func (server *Server) Revoked() []string {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return append([]string{}, server.revoked...)
}

func (server *Server) routeOAuth(routes *http.ServeMux, handler http.Handler) {
	routes.HandleFunc("/mcp", func(writer http.ResponseWriter, request *http.Request) {
		if !server.authorized(request) {
			writer.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer resource_metadata="%s/.well-known/oauth-protected-resource/mcp"`, server.Base))
			http.Error(writer, "unauthorized", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(writer, request)
	})
	routes.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, map[string]any{"resource": server.URL, "authorization_servers": []string{server.Base}, "resource_name": "Fake Tracker"})
	})
	routes.HandleFunc("/.well-known/oauth-authorization-server", func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, map[string]any{
			"issuer":                                server.Base,
			"authorization_endpoint":                server.Base + "/authorize",
			"token_endpoint":                        server.Base + "/token",
			"registration_endpoint":                 server.Base + "/register",
			"revocation_endpoint":                   server.Base + "/revoke",
			"response_types_supported":              []string{"code"},
			"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
			"code_challenge_methods_supported":      []string{"S256"},
			"token_endpoint_auth_methods_supported": []string{"none"},
		})
	})
	routes.HandleFunc("/register", func(writer http.ResponseWriter, request *http.Request) {
		var metadata map[string]any
		json.NewDecoder(request.Body).Decode(&metadata)
		metadata["client_id"] = "fake-client"
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusCreated)
		json.NewEncoder(writer).Encode(metadata)
	})
	routes.HandleFunc("/token", server.token)
	routes.HandleFunc("/revoke", func(writer http.ResponseWriter, request *http.Request) {
		request.ParseForm()
		server.mutex.Lock()
		server.revoked = append(server.revoked, request.PostForm.Get("token"))
		server.mutex.Unlock()
	})
}

func (server *Server) routeMetadataWithoutRegistration(routes *http.ServeMux) {
	routes.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, map[string]any{"resource": server.URL, "authorization_servers": []string{server.Base}})
	})
	routes.HandleFunc("/.well-known/oauth-authorization-server", func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, map[string]any{
			"issuer":                           server.Base,
			"authorization_endpoint":           server.Base + "/authorize",
			"token_endpoint":                   server.Base + "/token",
			"response_types_supported":         []string{"code"},
			"code_challenge_methods_supported": []string{"S256"},
		})
	})
}

func (server *Server) authorized(request *http.Request) bool {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return found && server.validTokens[token]
}

func (server *Server) token(writer http.ResponseWriter, request *http.Request) {
	request.ParseForm()
	server.mutex.Lock()
	defer server.mutex.Unlock()
	switch request.PostForm.Get("grant_type") {
	case "authorization_code":
		if request.PostForm.Get("code") != "good-code" {
			writeOAuthError(writer)
			return
		}
	case "refresh_token":
		if server.refuseRefresh || request.PostForm.Get("refresh_token") != "fake-refresh" {
			writeOAuthError(writer)
			return
		}
	default:
		writeOAuthError(writer)
		return
	}
	server.issued++
	access := fmt.Sprintf("fake-access-%d", server.issued)
	server.validTokens[access] = true
	writeJSON(writer, map[string]any{"access_token": access, "refresh_token": "fake-refresh", "token_type": "Bearer", "expires_in": 3600})
}

func writeOAuthError(writer http.ResponseWriter) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusBadRequest)
	writer.Write([]byte(`{"error":"invalid_grant"}`))
}

func writeJSON(writer http.ResponseWriter, value any) {
	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(value)
}
