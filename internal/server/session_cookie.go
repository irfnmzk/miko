package server

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"
)

const (
	legacySessionCookie = "miko_session"
	sessionCookieAge    = 400 * 24 * time.Hour
)

type sessionCookie struct {
	name string
}

func newSessionCookie(name string) sessionCookie {
	if name == "" {
		return sessionCookie{name: legacySessionCookie}
	}
	return sessionCookie{name: name}
}

func SessionCookieName(home string) string {
	digest := sha256.Sum256([]byte(home))
	return legacySessionCookie + "_" + hex.EncodeToString(digest[:4])
}

func (cookie sessionCookie) read(request *http.Request) (string, bool) {
	if found, err := request.Cookie(cookie.name); err == nil && found.Value != "" {
		return found.Value, false
	}
	if found, err := request.Cookie(legacySessionCookie); err == nil && found.Value != "" {
		return found.Value, true
	}
	return "", false
}

func (cookie sessionCookie) set(writer http.ResponseWriter, request *http.Request, token string) {
	http.SetCookie(writer, &http.Cookie{
		Name:     cookie.name,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionCookieAge.Seconds()),
		HttpOnly: true,
		Secure:   isHTTPS(request),
		SameSite: http.SameSiteLaxMode,
	})
}

func (cookie sessionCookie) clear(writer http.ResponseWriter, request *http.Request) {
	for _, name := range []string{cookie.name, legacySessionCookie} {
		http.SetCookie(writer, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: isHTTPS(request), SameSite: http.SameSiteLaxMode})
	}
}
