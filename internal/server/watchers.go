package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listWatchers(writer http.ResponseWriter, request *http.Request) {
	watchers, err := server.watchers.List(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, watchers)
}

func (server *Server) updateWatcher(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateWatcherRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.watchers.SetPausedByID(request.Context(), request.PathValue("id"), body.Paused); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) deleteWatcher(writer http.ResponseWriter, request *http.Request) {
	if err := server.watchers.DeleteByID(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
