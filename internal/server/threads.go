package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/member"
)

func (server *Server) listThreads(writer http.ResponseWriter, request *http.Request) {
	threads, err := server.threads.List(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, threads)
}

func (server *Server) startThread(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	started, err := server.threads.StartEmpty(ctx, request.PathValue("id"), member.CurrentID(ctx))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, server.threads.ToAPI(started))
}

func (server *Server) finishThread(writer http.ResponseWriter, request *http.Request) {
	if err := server.threads.Finish(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) stopThread(writer http.ResponseWriter, request *http.Request) {
	if err := server.threads.Stop(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
