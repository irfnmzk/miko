//go:build unix

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/terminal"
)

func newTerminalServer(t *testing.T) (*httptest.Server, api.Session) {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	hub := NewHub()
	sessions := session.NewService(session.Options{Store: database, Publisher: hub, ScratchRoot: filepath.Join(directory, "scratch")})
	terminals := terminal.NewManager(nil)
	t.Cleanup(terminals.CloseAll)
	created, err := sessions.CreateSession(context.Background(), api.CreateSessionRequest{Location: session.LocationScratch})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	httpServer := httptest.NewServer(New(Dependencies{Sessions: sessions, Terminals: terminals, Hub: hub, Tools: http.NotFoundHandler()}))
	t.Cleanup(httpServer.Close)
	return httpServer, created
}

func TestATerminalStreamsOverTheWebSocket(t *testing.T) {
	httpServer, created := newTerminalServer(t)
	response, err := http.Post(httpServer.URL+"/api/sessions/"+created.ID+"/terminals", "application/json", strings.NewReader(`{"columns":100,"rows":30}`))
	if err != nil || response.StatusCode != http.StatusCreated {
		t.Fatalf("open terminal: %v %v", err, response.Status)
	}
	var opened api.Terminal
	json.NewDecoder(response.Body).Decode(&opened)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, strings.Replace(httpServer.URL, "http", "ws", 1)+"/api/terminals/"+opened.ID+"/stream", nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer socket.CloseNow()

	resize, _ := json.Marshal(api.TerminalControl{Type: "resize", Columns: 120, Rows: 40})
	socket.Write(ctx, websocket.MessageText, resize)
	socket.Write(ctx, websocket.MessageBinary, []byte("stty size; pwd; exit 4\n"))

	var output bytes.Buffer
	var exit api.TerminalControl
	for exit.Type == "" {
		kind, data, err := socket.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v (output so far %q)", err, output.String())
		}
		if kind == websocket.MessageBinary {
			output.Write(data)
			continue
		}
		json.Unmarshal(data, &exit)
	}

	if !strings.Contains(output.String(), "40 120") || !strings.Contains(output.String(), created.Cwd) {
		t.Fatalf("expected the new size and the session folder, got %q", output.String())
	}
	if exit.Type != "exit" || exit.ExitCode != 4 {
		t.Fatalf("unexpected exit message %+v", exit)
	}
}
