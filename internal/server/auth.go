package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/auth"
)

const sessionCookie = "miko_session"

var openPaths = map[string]bool{
	"/api/auth/status":       true,
	"/api/auth/pair":         true,
	"/api/computers/join":    true,
	"/api/computers/connect": true,
}

type sessionKey struct{}

type gate struct {
	auth *auth.Service
	next http.Handler
}

func (gate *gate) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if !needsSession(request.URL.Path) {
		gate.next.ServeHTTP(writer, request)
		return
	}
	sessionID, signedIn := gate.sessionOf(request)
	if !signedIn {
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: "Sign in to use miko."})
		return
	}
	ctx, cancel := context.WithCancel(context.WithValue(request.Context(), sessionKey{}, sessionID))
	defer cancel()
	release := gate.auth.Hold(sessionID, cancel)
	defer release()
	gate.next.ServeHTTP(writer, request.WithContext(ctx))
}

func (gate *gate) sessionOf(request *http.Request) (string, bool) {
	cookie, err := request.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	session, signedIn := gate.auth.SessionOf(request.Context(), cookie.Value)
	return session.ID, signedIn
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
	routes.HandleFunc("POST /api/auth/pairing-codes", server.newPairingCode)
}

func (server *Server) authStatus(writer http.ResponseWriter, request *http.Request) {
	signedIn := false
	if cookie, err := request.Cookie(sessionCookie); err == nil {
		_, signedIn = server.auth.SessionOf(request.Context(), cookie.Value)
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
	http.SetCookie(writer, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int((400 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   isHTTPS(request),
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(writer, http.StatusOK, api.AuthStatus{SignedIn: true})
}

func (server *Server) signOut(writer http.ResponseWriter, request *http.Request) {
	server.auth.Revoke(context.WithoutCancel(request.Context()), currentSession(request))
	http.SetCookie(writer, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: isHTTPS(request), SameSite: http.SameSiteLaxMode})
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) listAuthSessions(writer http.ResponseWriter, request *http.Request) {
	records, err := server.auth.Sessions(request.Context())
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
	if err := server.auth.Revoke(context.WithoutCancel(request.Context()), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) newPairingCode(writer http.ResponseWriter, request *http.Request) {
	code, expiresAt, err := server.auth.NewPairingCode(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, api.PairingCode{Code: code, ExpiresAt: expiresAt.UTC().Format(time.RFC3339)})
}

func isHTTPS(request *http.Request) bool {
	return request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https")
}
