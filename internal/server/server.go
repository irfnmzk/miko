package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/bot"
	"github.com/irfnmzk/miko/internal/group"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/project"
	"github.com/irfnmzk/miko/internal/routine"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/terminal"
)

type Server struct {
	bots          *bot.Service
	groups        *group.Service
	routines      *routine.Service
	sessions      *session.Service
	terminals     *terminal.Manager
	projects      *project.Service
	screens       ScreenFinder
	userInterface fs.FS
}

type Dependencies struct {
	ListenAddress string
	AllowedHosts  []string
	Routines      *routine.Service
	Bots          *bot.Service
	Groups        *group.Service
	Tools         http.Handler
	Sessions      *session.Service
	Terminals     *terminal.Manager
	Projects      *project.Service
	Hub           *Hub
	Screens       ScreenFinder
	UserInterface fs.FS
}

func New(dependencies Dependencies) http.Handler {
	server := &Server{routines: dependencies.Routines, bots: dependencies.Bots, groups: dependencies.Groups, sessions: dependencies.Sessions, terminals: dependencies.Terminals, projects: dependencies.Projects, screens: dependencies.Screens, userInterface: dependencies.UserInterface}
	hub := dependencies.Hub
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/projects", server.listProjects)
	routes.HandleFunc("POST /api/projects", server.addProject)
	routes.HandleFunc("DELETE /api/projects/{id}", server.removeProject)
	routes.HandleFunc("POST /api/projects/{id}/git-init", server.initializeGit)
	routes.HandleFunc("GET /api/folders", server.listFolders)
	routes.HandleFunc("GET /api/sessions", server.listSessions)
	routes.HandleFunc("POST /api/sessions", server.createSession)
	routes.HandleFunc("GET /api/sessions/{id}/items", server.listItems)
	routes.HandleFunc("POST /api/sessions/{id}/messages", server.sendMessage)
	routes.HandleFunc("POST /api/sessions/{id}/cancel", server.cancelTurn)
	routes.HandleFunc("POST /api/sessions/{id}/takeovers/{itemId}", server.answerTakeover)
	routes.HandleFunc("POST /api/sessions/{id}/cards/{itemId}", server.answerCard)
	routes.HandleFunc("GET /api/sessions/{id}/diff", server.sessionDiff)
	routes.HandleFunc("GET /api/sessions/{id}/files", server.listFiles)
	routes.HandleFunc("GET /api/sessions/{id}/file", server.readFile)
	routes.HandleFunc("PUT /api/sessions/{id}/file", server.saveFile)
	routes.HandleFunc("GET /api/sessions/{id}/file-index", server.fileIndex)
	routes.HandleFunc("GET /api/sessions/{id}/raw/{path...}", server.rawFile)
	routes.HandleFunc("GET /api/harnesses", server.listHarnesses)
	routes.HandleFunc("GET /api/groups", server.listGroups)
	routes.HandleFunc("POST /api/groups", server.createGroup)
	routes.HandleFunc("PATCH /api/groups/{id}", server.updateGroup)
	routes.HandleFunc("DELETE /api/groups/{id}", server.deleteGroup)
	routes.HandleFunc("POST /api/groups/{id}/messages", server.sendGroupMessage)
	routes.HandleFunc("GET /api/bots", server.listBots)
	routes.HandleFunc("GET /api/bots/{id}/screen", server.streamScreen)
	routes.HandleFunc("PUT /api/bots/{id}/screen-control", server.holdScreen)
	routes.HandleFunc("POST /api/bots/{id}/computer/wake", server.wakeComputer)
	routes.HandleFunc("GET /api/bots/{id}/routines", server.listRoutines)
	routes.HandleFunc("PATCH /api/routines/{id}", server.updateRoutine)
	routes.HandleFunc("POST /api/routines/{id}/run", server.runRoutine)
	routes.HandleFunc("DELETE /api/routines/{id}", server.deleteRoutine)
	routes.HandleFunc("POST /api/bots", server.createBot)
	routes.HandleFunc("PATCH /api/bots/{id}", server.updateBot)
	routes.HandleFunc("DELETE /api/bots/{id}", server.archiveBot)
	routes.HandleFunc("GET /api/bots/{id}/jobs", server.listJobs)
	routes.HandleFunc("POST /api/bots/{id}/jobs/{version}/restore", server.restoreJob)
	routes.HandleFunc("GET /api/bots/{id}/memory", server.botMemory)
	if dependencies.Tools != nil {
		routes.Handle("POST /mcp", dependencies.Tools)
		routes.Handle("GET /mcp", dependencies.Tools)
	}
	routes.HandleFunc("PUT /api/sessions/{id}/selection", server.setSelection)
	routes.HandleFunc("POST /api/sessions/{id}/commands", server.runCommand)
	routes.HandleFunc("POST /api/attachments", server.uploadAttachment)
	routes.HandleFunc("GET /api/attachments/{attachmentId}", server.serveAttachment)
	routes.HandleFunc("GET /api/sessions/{id}/terminals", server.listTerminals)
	routes.HandleFunc("POST /api/sessions/{id}/terminals", server.openTerminal)
	routes.HandleFunc("DELETE /api/terminals/{terminalId}", server.closeTerminal)
	routes.HandleFunc("GET /api/terminals/{terminalId}/stream", server.streamTerminal)
	routes.HandleFunc("GET /ws", hub.ServeWebSocket)
	routes.HandleFunc("GET /", server.serveInterface)
	return newGuard(dependencies.ListenAddress, dependencies.AllowedHosts, routes)
}

func (server *Server) listSessions(writer http.ResponseWriter, request *http.Request) {
	sessions, err := server.sessions.Sessions(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, sessions)
}

func (server *Server) createSession(writer http.ResponseWriter, request *http.Request) {
	var body api.CreateSessionRequest
	if !readJSON(writer, request, &body) {
		return
	}
	created, err := server.sessions.CreateSession(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, created)
}

func (server *Server) listItems(writer http.ResponseWriter, request *http.Request) {
	items, err := server.sessions.Items(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, items)
}

func (server *Server) cancelTurn(writer http.ResponseWriter, request *http.Request) {
	if err := server.sessions.Cancel(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) answerTakeover(writer http.ResponseWriter, request *http.Request) {
	var body api.AnswerTakeoverRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.sessions.AnswerTakeover(request.Context(), request.PathValue("id"), request.PathValue("itemId"), body.Answer); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) sendMessage(writer http.ResponseWriter, request *http.Request) {
	var body api.SendMessageRequest
	if !readJSONLimit(writer, request, &body, 150<<20) {
		return
	}
	message, err := server.sessions.SendMessage(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, message)
}

func (server *Server) sessionDiff(writer http.ResponseWriter, request *http.Request) {
	scope := api.DiffScope(request.URL.Query().Get("scope"))
	diff, err := server.sessions.Diff(request.Context(), request.PathValue("id"), scope)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, diff)
}

func (server *Server) serveInterface(writer http.ResponseWriter, request *http.Request) {
	path := strings.TrimPrefix(request.URL.Path, "/")
	if path != "" && fileExists(server.userInterface, path) {
		http.ServeFileFS(writer, request, server.userInterface, path)
		return
	}
	if !fileExists(server.userInterface, "index.html") {
		http.Error(writer, "The web interface is not built. Run `make build`, or use `make dev`.", http.StatusNotFound)
		return
	}
	http.ServeFileFS(writer, request, server.userInterface, "index.html")
}

func fileExists(files fs.FS, path string) bool {
	info, err := fs.Stat(files, path)
	return err == nil && !info.IsDir()
}

func readJSON(writer http.ResponseWriter, request *http.Request, destination any) bool {
	return readJSONLimit(writer, request, destination, 1<<20)
}

func readJSONLimit(writer http.ResponseWriter, request *http.Request, destination any, limit int64) bool {
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, limit)).Decode(destination); err != nil {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid request body"})
		return false
	}
	return true
}

func writeJSON(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(body)
}

func writeError(writer http.ResponseWriter, err error) {
	var conflict *session.FileConflictError
	if message, isProblem := problem.Message(err); isProblem {
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: message})
		return
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeJSON(writer, http.StatusNotFound, api.ErrorResponse{Error: "not found"})
	case errors.As(err, &conflict):
		writeJSON(writer, http.StatusConflict, api.SaveFileConflict{Error: err.Error(), Current: conflict.Current})
	case errors.Is(err, session.ErrTurnRunning):
		writeJSON(writer, http.StatusConflict, api.ErrorResponse{Error: err.Error()})
	case errors.Is(err, session.ErrEmptyText):
		writeJSON(writer, http.StatusBadRequest, api.ErrorResponse{Error: err.Error()})
	default:
		writeJSON(writer, http.StatusInternalServerError, api.ErrorResponse{Error: err.Error()})
	}
}
