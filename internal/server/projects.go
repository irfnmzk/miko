package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) listProjects(writer http.ResponseWriter, request *http.Request) {
	projects, err := server.projects.Projects(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, projects)
}

func (server *Server) addProject(writer http.ResponseWriter, request *http.Request) {
	var body api.AddProjectRequest
	if !readJSON(writer, request, &body) {
		return
	}
	added, err := server.projects.Add(request.Context(), body.Path)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, added)
}

func (server *Server) removeProject(writer http.ResponseWriter, request *http.Request) {
	if err := server.projects.Remove(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) initializeGit(writer http.ResponseWriter, request *http.Request) {
	initialized, err := server.projects.InitializeGit(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, initialized)
}

func (server *Server) listFolders(writer http.ResponseWriter, request *http.Request) {
	listing, err := server.projects.Folders(request.Context(), request.URL.Query().Get("path"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, listing)
}
