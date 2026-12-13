package server

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/session"
)

const previewPolicy = "sandbox allow-scripts allow-forms allow-popups allow-downloads"

var extraContentTypes = map[string]string{
	".md":       "text/markdown; charset=utf-8",
	".markdown": "text/markdown; charset=utf-8",
	".ts":       "text/plain; charset=utf-8",
	".tsx":      "text/plain; charset=utf-8",
	".go":       "text/plain; charset=utf-8",
	".heic":     "image/heic",
	".heif":     "image/heif",
	".tif":      "image/tiff",
	".tiff":     "image/tiff",
	".epub":     "application/epub+zip",
	".ipynb":    "application/json",
	".sqlite":   "application/vnd.sqlite3",
	".db":       "application/vnd.sqlite3",
}

func (server *Server) rawFile(writer http.ResponseWriter, request *http.Request) {
	folder, err := server.sessions.Folder(request.Context(), request.PathValue("id"))
	if err != nil {
		writeError(writer, err)
		return
	}
	file, info, err := files.Open(folder, request.PathValue("path"))
	if err != nil {
		writeError(writer, session.FileProblem(err))
		return
	}
	defer file.Close()
	headers := writer.Header()
	headers.Set("Content-Type", contentTypeFor(info.Name()))
	headers.Set("Content-Security-Policy", previewPolicy)
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Cross-Origin-Resource-Policy", "same-site")
	if style, themed := pageThemeStyle(request.URL.Query().Get("theme")); themed && isPageDocument(info.Name()) && info.Size() <= themedPageLimit {
		document, err := io.ReadAll(file)
		if err != nil {
			writeError(writer, session.FileProblem(err))
			return
		}
		http.ServeContent(writer, request, info.Name(), info.ModTime(), bytes.NewReader(injectPageTheme(document, style)))
		return
	}
	http.ServeContent(writer, request, info.Name(), info.ModTime(), file)
}

func contentTypeFor(name string) string {
	extension := strings.ToLower(path.Ext(name))
	if known, found := extraContentTypes[extension]; found {
		return known
	}
	if detected := mime.TypeByExtension(extension); detected != "" {
		return detected
	}
	return "application/octet-stream"
}
