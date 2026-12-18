package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

var openPaths = map[string]bool{
	"/api/auth/status":       true,
	"/api/auth/pair":         true,
	"/api/computers/join":    true,
	"/api/computers/connect": true,
}

type sessionKey struct{}

type gate struct {
	auth    *auth.Service
	members *member.Service
	cookie  sessionCookie
	next    http.Handler
}

func (gate *gate) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if !needsSession(request.URL.Path) {
		gate.next.ServeHTTP(writer, request)
		return
	}
	session, signedIn := gate.sessionOf(writer, request)
	if !signedIn {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "Sign in to use miko."})
		return
	}
	current, err := gate.members.Find(request.Context(), session.MemberID)
	if err != nil {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "Sign in to use miko."})
		return
	}
	sessionID := session.ID
	ctx, cancel := context.WithCancel(member.WithCurrent(context.WithValue(request.Context(), sessionKey{}, sessionID), current))
	defer cancel()
	release := gate.auth.Hold(sessionID, cancel)
	defer release()
	gate.next.ServeHTTP(writer, request.WithContext(ctx))
}

func (gate *gate) sessionOf(writer http.ResponseWriter, request *http.Request) (store.AuthSession, bool) {
	token, legacy := gate.cookie.read(request)
	if token == "" {
		return store.AuthSession{}, false
	}
	session, signedIn := gate.auth.SessionOf(request.Context(), token)
	if signedIn && legacy {
		gate.cookie.set(writer, request, token)
	}
	return session, signedIn
}

func needsSession(path string) bool {
	if openPaths[path] {
		return false
	}
	return strings.HasPrefix(path, "/api/") || path == "/ws"
}

func currentSession(request *http.Request) string {
	sessionID, _ := request.Context().Value(sessionKey{}).(string)
	return sessionID
}

func (server *Server) addAuthRoutes(routes *http.ServeMux) {
	routes.HandleFunc("GET /api/auth/status", server.authStatus)
	routes.HandleFunc("POST /api/auth/pair", server.pair)
	routes.HandleFunc("POST /api/auth/sign-out", server.signOut)
	routes.HandleFunc("GET /api/auth/sessions", server.listAuthSessions)
	routes.HandleFunc("DELETE /api/auth/sessions/{id}", server.revokeAuthSession)
	routes.HandleFunc("POST /api/auth/pairing-codes", allowedWhen(server.hosting.Devices, server.newPairingCode))
	routes.HandleFunc("GET /api/me", server.me)
	routes.HandleFunc("PATCH /api/me", server.updateMe)
	routes.HandleFunc("PATCH /api/workspace", server.updateWorkspace)
	routes.HandleFunc("GET /api/members", server.listMembers)
	routes.HandleFunc("POST /api/members/invites", allowedWhen(server.hosting.Members, server.newInvite))
	routes.HandleFunc("PUT /api/members/{id}/limits", server.setMemberLimits)
	routes.HandleFunc("POST /api/members/{id}/sign-in-link", allowedWhen(server.hosting.Members, server.newSignInLink))
	routes.HandleFunc("GET /api/members/{id}/devices", server.listMemberDevices)
	routes.HandleFunc("DELETE /api/members/{id}", server.removeMember)
}

func (server *Server) authStatus(writer http.ResponseWriter, request *http.Request) {
	signedIn := false
	if token, _ := server.cookie.read(request); token != "" {
		_, signedIn = server.auth.SessionOf(request.Context(), token)
	}
	writeJSON(writer, http.StatusOK, api.AuthStatus{SignedIn: signedIn})
}

func (server *Server) pair(writer http.ResponseWriter, request *http.Request) {
	var body api.PairRequest
	if !readJSON(writer, request, &body) {
		return
	}
	token, err := server.auth.Pair(request.Context(), body.Code, body.Name)
	if err != nil {
		writeError(writer, err)
		return
	}
	server.members.PublishChanged()
	server.cookie.set(writer, request, token)
	writeJSON(writer, http.StatusOK, api.AuthStatus{SignedIn: true})
}

func (server *Server) signOut(writer http.ResponseWriter, request *http.Request) {
	server.auth.Revoke(context.WithoutCancel(request.Context()), currentSession(request))
	server.cookie.clear(writer, request)
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) listAuthSessions(writer http.ResponseWriter, request *http.Request) {
	server.writeDevices(writer, request, member.CurrentID(request.Context()))
}

func (server *Server) writeDevices(writer http.ResponseWriter, request *http.Request, memberID string) {
	records, err := server.auth.Sessions(request.Context(), memberID)
	if err != nil {
		writeError(writer, err)
		return
	}
	current := currentSession(request)
	sessions := make([]api.AuthSession, 0, len(records))
	for _, record := range records {
		sessions = append(sessions, api.AuthSession{
			ID:         record.ID,
			Name:       record.Name,
			CreatedAt:  record.CreatedAt.UTC().Format(time.RFC3339),
			LastSeenAt: record.LastSeenAt.UTC().Format(time.RFC3339),
			Current:    record.ID == current,
		})
	}
	writeJSON(writer, http.StatusOK, sessions)
}

func (server *Server) revokeAuthSession(writer http.ResponseWriter, request *http.Request) {
	device, err := server.auth.Session(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	if device.MemberID != member.CurrentID(request.Context()) {
		if err := member.RequireOwner(request.Context()); err != nil {
			writeError(writer, err)
			return
		}
	}
	if err := server.auth.Revoke(context.WithoutCancel(request.Context()), device.ID); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) newPairingCode(writer http.ResponseWriter, request *http.Request) {
	code, expiresAt, err := server.auth.NewDeviceCode(request.Context(), member.CurrentID(request.Context()))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, api.PairingCode{Code: code, ExpiresAt: expiresAt.UTC().Format(time.RFC3339)})
}

func isHTTPS(request *http.Request) bool {
	return request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https")
}
