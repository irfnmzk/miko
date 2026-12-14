package server

import (
	"mime"
	"net/http"
	"os"
	"time"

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

func (server *Server) uploadAttachment(writer http.ResponseWriter, request *http.Request) {
	name := request.URL.Query().Get("name")
	attachment, err := server.sessions.UploadAttachment(name, request.Header.Get("Content-Type"), request.Body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, attachment)
}

func (server *Server) serveAttachment(writer http.ResponseWriter, request *http.Request) {
	file, err := server.sessions.AttachmentFile(request.PathValue("attachmentId"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writer.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	if !file.Described {
		http.ServeFile(writer, request, file.Path)
		return
	}
	if file.ShowsInline() {
		writer.Header().Set("Content-Type", file.Attachment.MimeType)
	} else {
		writer.Header().Set("Content-Type", "application/octet-stream")
		writer.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Attachment.Name}))
	}
	content, err := os.Open(file.Path)
	if err != nil {
		http.NotFound(writer, request)
		return
	}
	defer content.Close()
	http.ServeContent(writer, request, "", time.Time{}, content)
}
