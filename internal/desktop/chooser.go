package desktop

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
)

type connectRequest struct {
	Link string `json:"link"`
}

type chooserActions struct {
	runHere     func() error
	connect     func(link string) error
	retry       func() error
	unreachable func() string
}

func chooserHandler(files fs.FS, actions chooserActions) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/auth/status", func(writer http.ResponseWriter, _ *http.Request) {
		answer(writer, http.StatusOK, api.AuthStatus{DesktopSetup: true, Unreachable: actions.unreachableServer()})
	})
	routes.HandleFunc("POST /api/desktop/run-here", func(writer http.ResponseWriter, request *http.Request) {
		finish(writer, actions.runHere())
	})
	routes.HandleFunc("POST /api/desktop/retry", func(writer http.ResponseWriter, request *http.Request) {
		finish(writer, actions.retryServer())
	})
	routes.HandleFunc("POST /api/desktop/connect", func(writer http.ResponseWriter, request *http.Request) {
		var body connectRequest
		if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1<<16)).Decode(&body); err != nil {
			answer(writer, http.StatusBadRequest, api.ErrorResponse{Error: "invalid request body"})
			return
		}
		finish(writer, actions.connect(body.Link))
	})
	routes.HandleFunc("GET /api/", func(writer http.ResponseWriter, _ *http.Request) {
		answer(writer, http.StatusNotFound, api.ErrorResponse{Error: "not found"})
	})
	routes.HandleFunc("GET /", func(writer http.ResponseWriter, request *http.Request) {
		serveApp(writer, request, files)
	})
	return sameOriginOnly(routes)
}

func (actions chooserActions) unreachableServer() string {
	if actions.unreachable == nil {
		return ""
	}
	return actions.unreachable()
}

func (actions chooserActions) retryServer() error {
	if actions.retry == nil {
		return errStillUnreachable
	}
	return actions.retry()
}

func sameOriginOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Header.Get("Origin") != "http://"+request.Host {
			answer(writer, http.StatusForbidden, api.ErrorResponse{Error: "cross-origin request refused"})
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func serveApp(writer http.ResponseWriter, request *http.Request, files fs.FS) {
	path := strings.TrimPrefix(request.URL.Path, "/")
	if info, err := fs.Stat(files, path); path != "" && err == nil && !info.IsDir() {
		http.ServeFileFS(writer, request, files, path)
		return
	}
	http.ServeFileFS(writer, request, files, "index.html")
}

func finish(writer http.ResponseWriter, err error) {
	if err == nil {
		writer.WriteHeader(http.StatusNoContent)
		return
	}
	message, known := problem.Message(err)
	if !known {
		message = err.Error()
	}
	answer(writer, http.StatusBadRequest, api.ErrorResponse{Error: message})
}

func answer(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(body)
}
