package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listGroups(writer http.ResponseWriter, request *http.Request) {
	groups, err := server.groups.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, groups)
}

func (server *Server) createGroup(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateGroupRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.groups.Create(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) updateGroup(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateGroupRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.groups.Update(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) deleteGroup(writer http.ResponseWriter, request *http.Request) {
	if err := server.groups.Delete(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) sendGroupMessage(writer http.ResponseWriter, request *http.Request) {
	var body api.SendMessageRequest
	if !readJSON(writer, request, &body) {
		return
	}
	item, err := server.groups.SendMessage(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, item)
}
