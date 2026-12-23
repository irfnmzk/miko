package mcp

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type progressNotification struct {
	Version string         `json:"jsonrpc"`
	Method  string         `json:"method"`
	Params  progressParams `json:"params"`
}

type progressParams struct {
	Token    json.RawMessage `json:"progressToken"`
	Progress int             `json:"progress"`
	Message  string          `json:"message"`
}

func progressToken(incoming request) (json.RawMessage, bool) {
	if incoming.Method != "tools/call" {
		return nil, false
	}
	var params struct {
		Meta struct {
			ProgressToken json.RawMessage `json:"progressToken"`
		} `json:"_meta"`
	}
	if json.Unmarshal(incoming.Params, &params) != nil {
		return nil, false
	}
	token := params.Meta.ProgressToken
	if len(token) == 0 || string(token) == "null" {
		return nil, false
	}
	return token, true
}

func acceptsStream(httpRequest *http.Request) bool {
	return strings.Contains(httpRequest.Header.Get("Accept"), "text/event-stream")
}

func (server *Server) answerWithProgress(writer http.ResponseWriter, ctx context.Context, toolbox Toolbox, incoming request, token json.RawMessage) {
	answered := make(chan response, 1)
	go func() {
		result, failure := server.handle(ctx, toolbox, incoming)
		answered <- response{Version: "2.0", ID: incoming.ID, Result: result, Error: failure}
	}()
	wait := time.NewTimer(server.streamAfter)
	defer wait.Stop()
	select {
	case outgoing := <-answered:
		writeResponse(writer, incoming.Method, outgoing)
		return
	case <-wait.C:
	}
	server.streamUntilAnswered(writer, ctx, incoming, token, answered)
}

func (server *Server) streamUntilAnswered(writer http.ResponseWriter, ctx context.Context, incoming request, token json.RawMessage, answered chan response) {
	flusher, canFlush := writer.(http.Flusher)
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.WriteHeader(http.StatusOK)
	send := func(body []byte) {
		writer.Write([]byte("event: message\ndata: " + strings.TrimSpace(string(body)) + "\n\n"))
		if canFlush {
			flusher.Flush()
		}
	}
	ticker := time.NewTicker(server.progressEvery)
	defer ticker.Stop()
	progress := 0
	for {
		select {
		case outgoing := <-answered:
			send(responseBody(incoming.Method, outgoing))
			return
		case <-ticker.C:
			progress++
			send(progressBody(token, progress))
		case <-ctx.Done():
			return
		}
	}
}

func responseBody(method string, outgoing response) []byte {
	body, err := encodeResponse(outgoing)
	if err != nil {
		log.Printf("encode mcp response to %s with id %s: %v", method, outgoing.ID, err)
		return internalErrorResponse(outgoing.ID)
	}
	return body
}

func progressBody(token json.RawMessage, progress int) []byte {
	body, _ := json.Marshal(progressNotification{Version: "2.0", Method: "notifications/progress", Params: progressParams{Token: token, Progress: progress, Message: progressMessage}})
	return body
}
