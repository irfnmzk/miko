package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/store"
)

func (server *Server) cliHarnessStatus(writer http.ResponseWriter, request *http.Request) {
	status, found := server.cliStatuses[request.PathValue("harness")]
	if !found {
		writeError(writer, store.ErrNotFound)
		return
	}
	writeJSON(writer, http.StatusOK, status(request.Context()))
}
