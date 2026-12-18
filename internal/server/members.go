package server

import (
	"net/http"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

func (server *Server) me(writer http.ResponseWriter, request *http.Request) {
	me, err := server.members.Me(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	me.Hosting = server.hosting
	writeJSON(writer, http.StatusOK, me)
}

func (server *Server) updateMe(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateMeRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.members.Rename(request.Context(), body.Name); err != nil {
		writeError(writer, err)
		return
	}
	server.me(writer, request)
}

func (server *Server) updateWorkspace(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateWorkspaceRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.members.RenameWorkspace(request.Context(), body.Name); err != nil {
		writeError(writer, err)
		return
	}
	server.me(writer, request)
}

func (server *Server) listMembers(writer http.ResponseWriter, request *http.Request) {
	members, err := server.members.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, members)
}

func (server *Server) newInvite(writer http.ResponseWriter, request *http.Request) {
	if err := member.RequireOwner(request.Context()); err != nil {
		writeError(writer, err)
		return
	}
	code, expiresAt, err := server.auth.NewInvite(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, api.PairingCode{Code: code, ExpiresAt: expiresAt.UTC().Format(time.RFC3339)})
}

func (server *Server) newSignInLink(writer http.ResponseWriter, request *http.Request) {
	if err := member.RequireOwner(request.Context()); err != nil {
		writeError(writer, err)
		return
	}
	target, err := server.members.Find(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	code, expiresAt, err := server.auth.NewDeviceCode(request.Context(), target.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, api.PairingCode{Code: code, ExpiresAt: expiresAt.UTC().Format(time.RFC3339)})
}

func (server *Server) setMemberLimits(writer http.ResponseWriter, request *http.Request) {
	var body api.UpdateMemberLimitsRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.members.SetLimits(request.Context(), request.PathValue("id"), body); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) listMemberDevices(writer http.ResponseWriter, request *http.Request) {
	if err := member.RequireOwner(request.Context()); err != nil {
		writeError(writer, err)
		return
	}
	server.writeDevices(writer, request, request.PathValue("id"))
}

func (server *Server) removeMember(writer http.ResponseWriter, request *http.Request) {
	memberID := request.PathValue("id")
	devices, err := server.auth.Sessions(request.Context(), memberID)
	if err != nil {
		writeError(writer, err)
		return
	}
	if err := server.members.Remove(request.Context(), memberID); err != nil {
		writeError(writer, err)
		return
	}
	sessionIDs := make([]string, 0, len(devices))
	for _, device := range devices {
		sessionIDs = append(sessionIDs, device.ID)
	}
	server.auth.EndMemberSessions(sessionIDs)
	writer.WriteHeader(http.StatusNoContent)
}
