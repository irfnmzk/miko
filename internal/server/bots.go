package server

import (
	"net/http"
	"strconv"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listBots(writer http.ResponseWriter, request *http.Request) {
	bots, err := server.bots.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, bots)
}

func (server *Server) createBot(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateBotRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.bots.Create(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) createFirstBot(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateBotRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, made, err := server.bots.CreateFirst(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	if !made {
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) updateBot(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateBotRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.bots.Update(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) orderBots(writer http.ResponseWriter, request *http.Request) {
	var body api.BotOrderRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.bots.Order(request.Context(), body); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) archiveBot(writer http.ResponseWriter, request *http.Request) {
	if err := server.bots.Archive(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) listJobs(writer http.ResponseWriter, request *http.Request) {
	jobs, err := server.bots.Jobs(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, jobs)
}

func (server *Server) restoreJob(writer http.ResponseWriter, request *http.Request) {
	version, err := strconv.Atoi(request.PathValue("version"))
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid version"})
		return
	}
	restored, err := server.bots.RestoreJob(request.Context(), request.PathValue("id"), version)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, restored)
}

func (server *Server) botMemory(writer http.ResponseWriter, request *http.Request) {
	memory, err := server.bots.Memory(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, memory)
}

func (server *Server) holdScreen(writer http.ResponseWriter, request *http.Request) {
	var body api.HoldScreenRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.bots.HoldScreen(request.Context(), request.PathValue("id"), body.Held); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) wakeComputer(writer http.ResponseWriter, request *http.Request) {
	if err := server.bots.WakeComputer(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
