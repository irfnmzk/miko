package server

import (
	"net/http"

	"github.com/irfnmzk/miko/internal/api"
)

const notOnTheDesktop = "This isn't available when miko runs in the desktop app."

func allowedWhen(allowed bool, handler http.HandlerFunc) http.HandlerFunc {
	if allowed {
		return handler
	}
	return func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, http.StatusForbidden, api.ErrorResponse{Error: notOnTheDesktop})
	}
}
