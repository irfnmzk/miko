package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

func (server *Server) listTasks(writer http.ResponseWriter, request *http.Request) {
	tasks, err := server.threads.Tasks(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, tasks)
}

func (server *Server) listBotPages(writer http.ResponseWriter, request *http.Request) {
	pages, err := server.threads.Pages(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, pages)
}

func (server *Server) startTask(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	var first api.SendMessageRequest
	if !readJSON(writer, request, &first) {
		return
	}
	started, err := server.threads.StartFromUser(ctx, request.PathValue("id"), member.CurrentID(ctx), first)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, started)
}

func (server *Server) openTaskThread(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	var first api.SendMessageRequest
	if !readJSON(writer, request, &first) {
		return
	}
	opened, err := server.threads.OpenForTask(ctx, request.PathValue("id"), member.CurrentID(ctx), first)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, opened)
}

func (server *Server) finishTask(writer http.ResponseWriter, request *http.Request) {
	if err := server.threads.Finish(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) reopenTask(writer http.ResponseWriter, request *http.Request) {
	if err := server.threads.Reopen(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) stopTask(writer http.ResponseWriter, request *http.Request) {
	if err := server.threads.Stop(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
