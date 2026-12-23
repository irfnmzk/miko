package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) addSharingRoutes(routes *http.ServeMux) {
	routes.HandleFunc("GET /api/sharing", ownerOnly(server.sharingStatus))
	routes.HandleFunc("PUT /api/sharing", ownerOnly(server.setSharing))
}

func (server *Server) sharingStatus(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, server.sharing.Status(request.Context()))
}

func (server *Server) setSharing(writer http.ResponseWriter, request *http.Request) {
	var body api.SharingRequest
	if !readJSON(writer, request, &body) {
		return
	}
	status, err := server.sharing.Set(request.Context(), body.On)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, status)
}
