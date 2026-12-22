package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/fleet"
)

func (server *Server) addStandalone(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateStandaloneRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.fleet.CreateStandalone(request.Context(), body.Name, request.Header.Get("Origin"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) registerPC(writer http.ResponseWriter, request *http.Request) {
	var body api.RegisterPCRequest
	if !readJSON(writer, request, &body) {
		return
	}
	joined, err := server.fleet.RegisterPC(request.Context(), body.Name)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, joined)
}

func (server *Server) newJoinToken(writer http.ResponseWriter, request *http.Request) {
	join, err := server.fleet.NewJoinToken(request.Context(), request.PathValue("id"), request.Header.Get("Origin"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, join)
}

func (server *Server) imageUpdate(writer http.ResponseWriter, request *http.Request) {
	update, err := server.fleet.ImageUpdate(request.Context(), request.PathValue("id"), request.Header.Get("Origin"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, update)
}

func (server *Server) joinComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.JoinComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	joined, err := server.fleet.Join(request.Context(), body)
	if err != nil {
		writeAgentError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, joined)
}

func (server *Server) connectComputer(writer http.ResponseWriter, request *http.Request) {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	if !found {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "missing computer token"})
		return
	}
	computerID, err := server.fleet.ComputerOfToken(request.Context(), token, agentReport(request.Header))
	if err != nil {
		writeAgentError(writer, err)
		return
	}
	socket, err := websocket.Accept(writer, request, nil)
	if err != nil {
		return
	}
	socket.SetReadLimit(-1)
	connection := websocket.NetConn(request.Context(), socket, websocket.MessageBinary)
	server.fleet.ServeComputer(request.Context(), computerID, connection)
}

func agentReport(header http.Header) fleet.AgentReport {
	protocol, _ := strconv.Atoi(header.Get(agent.ProtocolHeader))
	cpus, _ := strconv.ParseFloat(header.Get(agent.CPUsHeader), 64)
	memory, _ := strconv.Atoi(header.Get(agent.MemoryHeader))
	return fleet.AgentReport{Protocol: protocol, Image: header.Get(agent.ImageHeader), HostKey: header.Get(agent.HostKeyHeader), CPUs: cpus, MemoryMB: memory}
}

func writeAgentError(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, fleet.ErrUnknownComputer):
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "unknown computer"})
	case errors.Is(err, fleet.ErrNoLimits):
		writeJSON(writer, http.StatusPreconditionFailed, api.ErrorResponse{Error: err.Error()})
	case errors.Is(err, fleet.ErrOldAgent):
		writeJSON(writer, http.StatusUpgradeRequired, api.ErrorResponse{Error: err.Error()})
	default:
		writeError(writer, err)
	}
}
