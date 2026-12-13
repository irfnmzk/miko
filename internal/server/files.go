package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listFiles(writer http.ResponseWriter, request *http.Request) {
	listing, err := server.sessions.ListFiles(request.Context(), request.PathValue("id"), request.URL.Query().Get("path"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, listing)
}

func (server *Server) readFile(writer http.ResponseWriter, request *http.Request) {
	file, err := server.sessions.ReadFile(request.Context(), request.PathValue("id"), request.URL.Query().Get("path"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, file)
}

func (server *Server) saveFile(writer http.ResponseWriter, request *http.Request) {
	var body api.SaveFileRequest
	if !readJSONLimit(writer, request, &body, 4<<20) {
		return
	}
	file, err := server.sessions.SaveFile(request.Context(), request.PathValue("id"), request.URL.Query().Get("path"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, file)
}

func (server *Server) fileIndex(writer http.ResponseWriter, request *http.Request) {
	index, err := server.sessions.FileIndex(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, index)
}
