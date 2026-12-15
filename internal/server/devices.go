package server

import (
	"net/http"
	"strings"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) addDevice(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateDeviceRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.fleet.CreateDevice(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) connectDevice(writer http.ResponseWriter, request *http.Request) {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	if !found {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "missing device token"})
		return
	}
	computerID, err := server.fleet.DeviceOf(request.Context(), token)
	if err != nil {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "unknown device"})
		return
	}
	socket, err := websocket.Accept(writer, request, nil)
	if err != nil {
		return
	}
	socket.SetReadLimit(-1)
	connection := websocket.NetConn(request.Context(), socket, websocket.MessageBinary)
	server.fleet.ServeDevice(request.Context(), computerID, connection)
}
