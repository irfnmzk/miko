package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/terminal"
)

const terminalWriteTimeout = 10 * time.Second

func ToAPITerminal(info terminal.Info) api.Terminal {
	return api.Terminal{
		ID:        info.ID,
		SessionID: info.SessionID,
		Title:     info.Title,
		Running:   info.Running,
		ExitCode:  info.ExitCode,
		CreatedAt: info.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (server *Server) listTerminals(writer http.ResponseWriter, request *http.Request) {
	sessionID := request.PathValue("id")
	if _, err := server.sessions.Folder(request.Context(), sessionID); err != nil {
		writeError(writer, err)
		return
	}
	terminals := []api.Terminal{}
	for _, info := range server.terminals.List(sessionID) {
		terminals = append(terminals, ToAPITerminal(info))
	}
	writeJSON(writer, http.StatusOK, terminals)
}

func (server *Server) openTerminal(writer http.ResponseWriter, request *http.Request) {
	var body api.OpenTerminalRequest
	if !readJSON(writer, request, &body) {
		return
	}
	sessionID := request.PathValue("id")
	folder, err := server.sessions.Folder(request.Context(), sessionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	info, err := server.terminals.Open(sessionID, folder, body.Columns, body.Rows)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, ToAPITerminal(info))
}

func (server *Server) closeTerminal(writer http.ResponseWriter, request *http.Request) {
	if err := server.terminals.Close(request.PathValue("terminalId")); err != nil {
		writeError(writer, terminalError(err))
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) streamTerminal(writer http.ResponseWriter, request *http.Request) {
	running, err := server.terminals.Get(request.PathValue("terminalId"))
	if err != nil {
		writeError(writer, terminalError(err))
		return
	}
	socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{OriginPatterns: allowedOrigins})
	if err != nil {
		return
	}
	defer socket.CloseNow()
	socket.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()
	scrollback, output, detach := running.Attach()
	defer detach()
	go readTerminalInput(ctx, cancel, socket, running)
	if len(scrollback) > 0 && writeTerminal(ctx, socket, websocket.MessageBinary, scrollback) != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case chunk, open := <-output:
			if !open {
				finishTerminalStream(ctx, socket, running)
				return
			}
			if writeTerminal(ctx, socket, websocket.MessageBinary, chunk) != nil {
				return
			}
		}
	}
}

func readTerminalInput(ctx context.Context, cancel context.CancelFunc, socket *websocket.Conn, running *terminal.Terminal) {
	defer cancel()
	for {
		kind, data, err := socket.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			running.Write(data)
			continue
		}
		var control api.TerminalControl
		if json.Unmarshal(data, &control) == nil && control.Type == "resize" {
			running.Resize(control.Columns, control.Rows)
		}
	}
}

func finishTerminalStream(ctx context.Context, socket *websocket.Conn, running *terminal.Terminal) {
	info := running.Info()
	if info.Running {
		socket.Close(websocket.StatusTryAgainLater, "output fell behind")
		return
	}
	encoded, _ := json.Marshal(api.TerminalControl{Type: "exit", ExitCode: info.ExitCode})
	writeTerminal(ctx, socket, websocket.MessageText, encoded)
	socket.Close(websocket.StatusNormalClosure, "terminal exited")
}

func writeTerminal(ctx context.Context, socket *websocket.Conn, kind websocket.MessageType, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, terminalWriteTimeout)
	defer cancel()
	return socket.Write(ctx, kind, data)
}

func terminalError(err error) error {
	if errors.Is(err, terminal.ErrNotFound) {
		return store.ErrNotFound
	}
	return err
}
