package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listSections(writer http.ResponseWriter, request *http.Request) {
	sections, err := server.sections.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, sections)
}

func (server *Server) createSection(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateSectionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.sections.Create(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) renameSection(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateSectionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	renamed, err := server.sections.Rename(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, renamed)
}

func (server *Server) deleteSection(writer http.ResponseWriter, request *http.Request) {
	if err := server.sections.Delete(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
