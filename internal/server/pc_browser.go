package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/pcbrowser"
)

const browserInputLimit = 1 << 16

func (server *Server) streamPCBrowser(writer http.ResponseWriter, request *http.Request) {
	viewer, err := websocket.Accept(writer, request, &websocket.AcceptOptions{OriginPatterns: allowedOrigins})
	if err != nil {
		return
	}
	defer viewer.CloseNow()
	viewer.SetReadLimit(browserInputLimit)
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()
	send := viewerSender(ctx, viewer)
	browser, shown, err := server.fleet.OpenPCBrowser(ctx, request.PathValue("id"))
	if err != nil {
		send(api.BrowserView{Type: api.BrowserViewClosed})
		viewer.Close(websocket.StatusNormalClosure, "browser closed")
		return
	}
	defer browser.Close()
	inputs := make(chan api.BrowserInput)
	go readBrowserInputs(ctx, cancel, viewer, inputs)
	if err := pcbrowser.Serve(ctx, browser, shown, send, inputs); err != nil {
		send(api.BrowserView{Type: api.BrowserViewError, Error: err.Error()})
	}
	viewer.Close(websocket.StatusNormalClosure, "")
}

func viewerSender(ctx context.Context, viewer *websocket.Conn) func(api.BrowserView) {
	return func(view api.BrowserView) {
		encoded, err := json.Marshal(view)
		if err == nil {
			viewer.Write(ctx, websocket.MessageText, encoded)
		}
	}
}

func readBrowserInputs(ctx context.Context, cancel context.CancelFunc, viewer *websocket.Conn, inputs chan<- api.BrowserInput) {
	defer cancel()
	defer close(inputs)
	for {
		_, data, err := viewer.Read(ctx)
		if err != nil {
			return
		}
		var input api.BrowserInput
		if json.Unmarshal(data, &input) != nil {
			continue
		}
		select {
		case inputs <- input:
		case <-ctx.Done():
			return
		}
	}
}

func (server *Server) startPCBrowser(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.StartPCBrowser(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) showPCBrowser(writer http.ResponseWriter, request *http.Request) {
	var body api.BrowserWindowRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.fleet.ShowPCBrowser(request.Context(), request.PathValue("id"), body.Visible); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
