package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type slowToolbox struct {
	delay time.Duration
}

func (slowToolbox) Tools() []Tool {
	return []Tool{{Name: "wait", Description: "Waits", InputSchema: json.RawMessage(`{"type":"object"}`)}}
}

func (toolbox slowToolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (Result, error) {
	select {
	case <-time.After(toolbox.delay):
		return TextResult("the user allowed it"), nil
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}

func newSlowServer(delay time.Duration) *Server {
	server := NewServer("miko", func(token string) (Toolbox, bool) {
		return slowToolbox{delay: delay}, true
	})
	server.streamAfter = 10 * time.Millisecond
	server.progressEvery = 10 * time.Millisecond
	return server
}

func callWithAccept(server *Server, accept string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	request.Header.Set("Accept", accept)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

const waitCall = `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"wait","_meta":{"progressToken":"token-1"}}}`

func TestASlowToolCallStreamsProgressUntilItAnswers(t *testing.T) {
	recorder := callWithAccept(newSlowServer(80*time.Millisecond), "application/json, text/event-stream", waitCall)

	if recorder.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("expected an event stream, got %q", recorder.Header().Get("Content-Type"))
	}
	events := strings.Split(strings.TrimSpace(recorder.Body.String()), "\n\n")
	if len(events) < 2 {
		t.Fatalf("expected progress before the answer, got %q", recorder.Body.String())
	}
	if !strings.Contains(events[0], `"method":"notifications/progress"`) || !strings.Contains(events[0], `"progressToken":"token-1"`) {
		t.Fatalf("expected a progress notification first, got %q", events[0])
	}
	last := events[len(events)-1]
	if !strings.HasPrefix(last, "event: message\ndata: ") || !strings.Contains(last, `"id":7`) || !strings.Contains(last, "the user allowed it") {
		t.Fatalf("expected the answer last, got %q", last)
	}
}

func TestAQuickToolCallAnswersWithPlainJSON(t *testing.T) {
	recorder := callWithAccept(newSlowServer(0), "application/json, text/event-stream", waitCall)

	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected plain JSON, got %q", recorder.Header().Get("Content-Type"))
	}
	if !strings.Contains(recorder.Body.String(), "the user allowed it") {
		t.Fatalf("unexpected body %q", recorder.Body.String())
	}
}

func TestASlowToolCallWithoutAProgressTokenAnswersWithPlainJSON(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"wait"}}`
	recorder := callWithAccept(newSlowServer(40*time.Millisecond), "application/json, text/event-stream", body)

	if recorder.Header().Get("Content-Type") != "application/json" || strings.Contains(recorder.Body.String(), "progress") {
		t.Fatalf("expected plain JSON without progress, got %q", recorder.Body.String())
	}
}

func TestASlowToolCallFromAClientWithoutStreamsAnswersWithPlainJSON(t *testing.T) {
	recorder := callWithAccept(newSlowServer(40*time.Millisecond), "application/json", waitCall)

	if recorder.Header().Get("Content-Type") != "application/json" || strings.Contains(recorder.Body.String(), "progress") {
		t.Fatalf("expected plain JSON without progress, got %q", recorder.Body.String())
	}
}
