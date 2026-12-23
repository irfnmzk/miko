package server

import (
	"net"
	"net/http"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

const (
	clientHeader     = "Miko-Client"
	appClient        = "app"
	openInAppMessage = "Open this in the miko app."
	screenViewerPage = "/screen.html"
)

const openInAppPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>miko</title>
<style>
:root { color-scheme: light dark; font-family: system-ui, sans-serif; }
body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 16px; box-sizing: border-box; background: Canvas; color: CanvasText; }
main { max-width: 22rem; text-align: center; }
h1 { font-size: 1.25rem; margin: 0 0 0.5rem; }
p { margin: 0; opacity: 0.75; line-height: 1.5; }
</style>
</head>
<body>
<main>
<h1>Open this in the miko app</h1>
<p>This miko runs in the desktop app. Pair your phone from the desktop's Settings → Devices, then open it in the miko app.</p>
</main>
</body>
</html>
`

func fromApp(request *http.Request) bool {
	return request.Header.Get(clientHeader) == appClient
}

func arrivedOnLoopback(request *http.Request) bool {
	local, found := request.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !found {
		return true
	}
	tcp, isTCP := local.(*net.TCPAddr)
	return !isTCP || tcp.IP.IsLoopback()
}

func isScreenViewerFile(path string) bool {
	return path == screenViewerPage || strings.HasPrefix(path, "/assets/")
}

func (gate *gate) allowsAwayRequest(writer http.ResponseWriter, request *http.Request) bool {
	if ticketFromProtocols(request) != "" || isScreenViewerFile(request.URL.Path) {
		return true
	}
	if _, signedIn := gate.sessionOf(writer, request); signedIn {
		return true
	}
	switch {
	case request.URL.Path == "/api/auth/pair" && fromApp(request):
		return true
	case request.URL.Path == "/api/auth/status":
		return true
	case isAPI(request.URL.Path):
		writeJSON(writer, http.StatusUnauthorized, api.ErrorResponse{Error: openInAppMessage})
		return false
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(http.StatusForbidden)
	writer.Write([]byte(openInAppPage))
	return false
}

func isAPI(path string) bool {
	return strings.HasPrefix(path, "/api/") || path == "/ws"
}
