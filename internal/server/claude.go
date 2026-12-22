package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) claudeHarnessStatus(writer http.ResponseWriter, request *http.Request) {
	status := api.ClaudeStatus{Limits: []api.ClaudeLimit{}}
	if server.claudeStatus != nil {
		status = server.claudeStatus(request.Context())
	}
	writeJSON(writer, http.StatusOK, status)
}
