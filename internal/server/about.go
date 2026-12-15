package server

import (
	"net/http"
	"runtime/debug"

	"github.com/irfnmzk/miko/internal/api"
)

func (server *Server) about(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, buildDetails())
}

func buildDetails() api.AboutResponse {
	details := api.AboutResponse{Version: "development build"}
	info, found := debug.ReadBuildInfo()
	if !found {
		return details
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		details.Version = info.Main.Version
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			details.Revision = setting.Value
		case "vcs.time":
			details.BuiltAt = setting.Value
		}
	}
	return details
}
