package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

type ScreenFinder func(ctx context.Context, botID string) (string, error)

const (
	screenSubprotocol       = "binary"
	screenKeepAwakeInterval = time.Minute
)

func (server *Server) streamScreen(writer http.ResponseWriter, request *http.Request) {
	if server.screens == nil {
		writeError(writer, errors.New("this workspace has no bot computer"))
		return
	}
	target, err := server.screens(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()
	upstream, _, err := websocket.Dial(ctx, target, &websocket.DialOptions{Subprotocols: []string{screenSubprotocol}})
	if err != nil {
		writeError(writer, errors.New("the bot's screen is not reachable yet; try again in a moment"))
		return
	}
	defer upstream.CloseNow()
	viewer, err := websocket.Accept(writer, request, &websocket.AcceptOptions{
		OriginPatterns: allowedOrigins,
		Subprotocols:   []string{screenSubprotocol},
	})
	if err != nil {
		return
	}
	defer viewer.CloseNow()
	upstream.SetReadLimit(-1)
	viewer.SetReadLimit(1 << 20)
	go server.keepScreenAwake(ctx, request.PathValue("id"))
	go relayScreen(ctx, cancel, viewer, upstream)
	relayScreen(ctx, cancel, upstream, viewer)
	viewer.Close(websocket.StatusNormalClosure, "screen closed")
}

func (server *Server) keepScreenAwake(ctx context.Context, botID string) {
	ticker := time.NewTicker(screenKeepAwakeInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			server.screens(ctx, botID)
		}
	}
}

func relayScreen(ctx context.Context, cancel context.CancelFunc, from *websocket.Conn, to *websocket.Conn) {
	defer cancel()
	for {
		kind, data, err := from.Read(ctx)
		if err != nil {
			return
		}
		if err := to.Write(ctx, kind, data); err != nil {
			return
		}
	}
}
