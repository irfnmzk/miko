package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) addAgentAccount(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateAgentAccountRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.accounts.Add(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) updateAgentAccount(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateAgentAccountRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.accounts.SetReserved(request.Context(), request.PathValue("id"), body.Reserved)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) removeAgentAccount(writer http.ResponseWriter, request *http.Request) {
	if err := server.accounts.Remove(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
