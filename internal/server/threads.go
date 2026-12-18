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

func (server *Server) listGroupTasks(writer http.ResponseWriter, request *http.Request) {
	tasks, err := server.threads.GroupTasks(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, tasks)
}

func (server *Server) addGroupTask(writer http.ResponseWriter, request *http.Request) {
	var body api.NewGroupTaskRequest
	if !readJSON(writer, request, &body) {
		return
	}
	task, err := server.threads.AddGroupTask(request.Context(), request.PathValue("id"), body.Title, body.Notes)
	if err != nil {
		writeError(writer, err)
		return
	}
	listed, err := server.threads.Task(request.Context(), task.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, listed)
}

func (server *Server) giveTask(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	var body api.GiveTaskRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if _, err := server.threads.Take(ctx, request.PathValue("id"), body.BotID, "", member.CurrentID(ctx)); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
