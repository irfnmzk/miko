package server

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
)

var signInPage = template.Must(template.New("sign-in").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>miko</title>
<style>
body { font-family: system-ui, sans-serif; display: grid; place-items: center; min-height: 100vh; margin: 0; background: #fafafa; color: #111; }
main { max-width: 22rem; padding: 1.5rem; text-align: center; }
h1 { font-size: 1.1rem; font-weight: 600; margin: 0 0 0.5rem; }
p { color: #555; margin: 0; line-height: 1.5; }
@media (prefers-color-scheme: dark) { body { background: #111; color: #eee; } p { color: #aaa; } }
</style>
</head>
<body>
<main>
<h1>{{.Heading}}</h1>
<p>{{.Message}}</p>
</main>
{{if .Close}}<script>setTimeout(function () { window.close(); }, 800);</script>{{end}}
</body>
</html>
`))

type signInPageContent struct {
	Heading string
	Message string
	Close   bool
}

func (server *Server) listConnections(writer http.ResponseWriter, request *http.Request) {
	connections, err := server.connections.List(request.Context())
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, connections)
}

func (server *Server) connectionDetails(writer http.ResponseWriter, request *http.Request) {
	details, err := server.connections.Details(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, details)
}

func (server *Server) checkServer(writer http.ResponseWriter, request *http.Request) {
	var body api.CheckServerRequest
	if !readJSON(writer, request, &body) {
		return
	}
	check, err := server.connections.Check(request.Context(), body.URL)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, check)
}

func (server *Server) addConnection(writer http.ResponseWriter, request *http.Request) {
	var body api.ConnectRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if !originMatches(request, body.Origin) {
		writeError(writer, errWrongOrigin)
		return
	}
	response, err := server.connections.Add(request.Context(), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (server *Server) removeConnection(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.Remove(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) reconnect(writer http.ResponseWriter, request *http.Request) {
	var body api.ReconnectRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if !originMatches(request, body.Origin) {
		writeError(writer, errWrongOrigin)
		return
	}
	response, err := server.connections.Reconnect(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (server *Server) setToolRule(writer http.ResponseWriter, request *http.Request) {
	var body api.SetToolRuleRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if err := server.connections.SetToolRule(request.Context(), request.PathValue("id"), request.PathValue("tool"), body.Rule); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) grantConnection(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.Grant(request.Context(), request.PathValue("id"), request.PathValue("botId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) revokeConnection(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.Revoke(request.Context(), request.PathValue("id"), request.PathValue("botId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) connectProposal(writer http.ResponseWriter, request *http.Request) {
	var body api.ConnectRequest
	if !readJSON(writer, request, &body) {
		return
	}
	if !originMatches(request, body.Origin) {
		writeError(writer, errWrongOrigin)
		return
	}
	response, err := server.connections.ConnectProposal(request.Context(), request.PathValue("id"), body)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (server *Server) allowProposal(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.AllowProposal(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) dismissProposal(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.DismissProposal(request.Context(), request.PathValue("id")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) dismissConnectionCard(writer http.ResponseWriter, request *http.Request) {
	if err := server.connections.DismissCard(request.Context(), request.PathValue("itemId")); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (server *Server) signInState(writer http.ResponseWriter, request *http.Request) {
	state, err := server.connections.SignInState(request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (server *Server) finishSignIn(writer http.ResponseWriter, request *http.Request) {
	state := server.connections.FinishSignIn(request.URL.Query())
	content := signInPageContent{Heading: "Signed in", Message: "You can close this tab and go back to miko.", Close: true}
	switch state.Status {
	case api.SignInFailed:
		content = signInPageContent{Heading: "Sign-in failed", Message: state.Error}
	case api.SignInWaiting:
		content = signInPageContent{Heading: "Almost done", Message: "miko is still finishing. Go back to miko to see the result."}
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	signInPage.Execute(writer, content)
}

var errWrongOrigin = problem.New("miko needs the page's own origin to finish signing in.")

func originMatches(request *http.Request, origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, request.Host)
}
