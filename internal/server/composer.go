package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listHarnesses(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.sessions.Harnesses(request.Context()))
}

func (server *Server) setSelection(writer http.ResponseWriter, request *http.Request) {
	var body api.SelectionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	updated, err := server.sessions.SetSelection(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, updated)
}

func (server *Server) runCommand(writer http.ResponseWriter, request *http.Request) {
	var body api.RunCommandRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.sessions.RunCommand(request.Context(), request.PathValue("id"), body.Name); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) serveAttachment(writer http.ResponseWriter, request *http.Request) {
	path, err := server.sessions.AttachmentPath(request.PathValue("attachmentId"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writer.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(writer, request, path)
}
