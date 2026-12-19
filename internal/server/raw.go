package server

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/member"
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
	sessionID := request.PathValue("id")
	var botFile session.BotFile
	var isBot bool
	var err error
	if record, readErr := server.store.Session(request.Context(), sessionID); readErr == nil && record.BotID != "" {
		bot, botErr := server.store.Bot(request.Context(), record.BotID)
		if botErr != nil {
			writeError(writer, botErr)
			return
		}
		_, signedIn := member.Current(request.Context())
		if signedIn && bot.OwnerID != member.CurrentID(request.Context()) {
			botFile, isBot, err = server.sessions.ReadPublishedBotFile(sessionID, request.PathValue("path"))
		} else {
			botFile, isBot, err = server.sessions.ReadBotFile(request.Context(), sessionID, request.PathValue("path"))
		}
	} else {
		botFile, isBot, err = server.sessions.ReadBotFile(request.Context(), sessionID, request.PathValue("path"))
	}
	if err != nil && isBot {
		writeError(writer, session.FileProblem(err))
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	if isBot {
		servePreview(writer, request, botFile.Name, time.Time{}, botFile.Content)
		return
	}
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
	if isThemedRequest(request, info.Name(), info.Size()) {
		document, err := io.ReadAll(file)
		if err != nil {
			writeError(writer, session.FileProblem(err))
			return
		}
		servePreview(writer, request, info.Name(), info.ModTime(), document)
		return
	}
	setPreviewHeaders(writer, info.Name())
	http.ServeContent(writer, request, info.Name(), info.ModTime(), file)
}

func servePreview(writer http.ResponseWriter, request *http.Request, name string, modified time.Time, document []byte) {
	setPreviewHeaders(writer, name)
	if isThemedRequest(request, name, int64(len(document))) {
		style, _ := pageThemeStyle(request.URL.Query().Get("theme"))
		document = injectPageTheme(document, style)
	}
	http.ServeContent(writer, request, name, modified, bytes.NewReader(document))
}

func isThemedRequest(request *http.Request, name string, size int64) bool {
	_, themed := pageThemeStyle(request.URL.Query().Get("theme"))
	return themed && isPageDocument(name) && size <= themedPageLimit
}

func setPreviewHeaders(writer http.ResponseWriter, name string) {
	headers := writer.Header()
	headers.Set("Content-Type", contentTypeFor(name))
	headers.Set("Content-Security-Policy", previewPolicy)
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Cross-Origin-Resource-Policy", "same-site")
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
