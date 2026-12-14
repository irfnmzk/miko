package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listRoutines(writer http.ResponseWriter, request *http.Request) {
	routines, err := server.routines.List(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, routines)
}

func (server *Server) updateRoutine(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateRoutineRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.routines.SetPausedByID(request.Context(), request.PathValue("id"), body.Paused); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) runRoutine(writer http.ResponseWriter, request *http.Request) {
	if err := server.routines.RunNow(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusAccepted)
}

func (server *Server) deleteRoutine(writer http.ResponseWriter, request *http.Request) {
	if err := server.routines.DeleteByID(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
