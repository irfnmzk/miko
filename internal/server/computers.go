package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listComputers(writer http.ResponseWriter, request *http.Request) {
	computers, err := server.fleet.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, computers)
}

func (server *Server) computerAccess(writer http.ResponseWriter, request *http.Request) {
	access, err := server.fleet.Access()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, access)
}

func (server *Server) scanComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.ScanComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	scanned, err := server.fleet.Scan(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, scanned)
}

func (server *Server) addComputer(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateComputerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.fleet.Create(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) removeComputer(writer http.ResponseWriter, request *http.Request) {
	if err := server.fleet.Delete(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) checkComputer(writer http.ResponseWriter, request *http.Request) {
	check, err := server.fleet.Check(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, check)
}

func (server *Server) moveBot(writer http.ResponseWriter, request *http.Request) {
	var body api.MoveBotRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.fleet.Move(request.Context(), request.PathValue("id"), body.ComputerID, body.Force); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusAccepted)
}

func (server *Server) dismissMove(writer http.ResponseWriter, request *http.Request) {
	server.fleet.DismissMove(request.Context(), request.PathValue("id"))
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) setupStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.setup.Status(request.Context()))
}

func (server *Server) currentUsage(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.usage.Current(request.Context(), request.URL.Query().Get("fresh") == "1"))
}
