package server

import (
	"bytes"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
)

func (server *Server) messageFile(writer http.ResponseWriter, request *http.Request) {
	index, err := strconv.Atoi(request.PathValue("index"))
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid file index"})
		return
	}
	file, err := server.sessions.ReadMessageFile(request.Context(), request.PathValue("id"), request.PathValue("itemId"), index)
	if err != nil {
		writeError(writer, session.FileProblem(err))
		return
	}
	setPreviewHeaders(writer, file.Name)
	if !strings.HasPrefix(contentTypeFor(file.Name), "image/") {
		writer.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	}
	http.ServeContent(writer, request, file.Name, time.Time{}, bytes.NewReader(file.Content))
}
