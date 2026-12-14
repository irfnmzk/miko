//go:build unix

package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func newRawServer(t *testing.T) (*httptest.Server, store.Session) {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	hub := NewHub()
	sessions := session.NewService(session.Options{Store: database, Publisher: hub})
	folder := filepath.Join(directory, "group")
	os.MkdirAll(folder, 0o755)
	created, err := sessions.CreateGroupChat(context.Background(), folder, "team")
	if err != nil {
		t.Fatalf("create group chat: %v", err)
	}
	httpServer := httptest.NewServer(New(Dependencies{Sessions: sessions, Hub: hub, Tools: http.NotFoundHandler()}))
	t.Cleanup(httpServer.Close)
	return httpServer, created
}

func TestRawFilesAreServedSandboxedFromTheSessionFolder(t *testing.T) {
	httpServer, created := newRawServer(t)
	os.MkdirAll(filepath.Join(created.Cwd, "site"), 0o755)
	os.WriteFile(filepath.Join(created.Cwd, "site", "index.html"), []byte("<h1>hi</h1>"), 0o644)

	response, err := http.Get(httpServer.URL + "/api/sessions/" + created.ID + "/raw/site/index.html")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()

	if response.StatusCode != http.StatusOK || string(body) != "<h1>hi</h1>" {
		t.Fatalf("unexpected response %d %q", response.StatusCode, body)
	}
	if !strings.HasPrefix(response.Header.Get("Content-Type"), "text/html") || !strings.HasPrefix(response.Header.Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("expected sandboxed html, got %v", response.Header)
	}
	escape, _ := http.Get(httpServer.URL + "/api/sessions/" + created.ID + "/raw/..%2F..%2Fetc%2Fpasswd")
	if escape.StatusCode == http.StatusOK {
		t.Fatal("expected an escaping path to be refused")
	}
}

func TestRawHtmlGetsTheThemeOnlyWhenAsked(t *testing.T) {
	httpServer, created := newRawServer(t)
	os.WriteFile(filepath.Join(created.Cwd, "page.html"), []byte("<html><head></head><body>hi</body></html>"), 0o644)
	os.WriteFile(filepath.Join(created.Cwd, "notes.txt"), []byte("<head></head>"), 0o644)
	base := httpServer.URL + "/api/sessions/" + created.ID + "/raw/"

	read := func(url string) string {
		response, err := http.Get(url)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		return string(body)
	}

	if body := read(base + "page.html"); body != "<html><head></head><body>hi</body></html>" {
		t.Fatalf("expected the page unchanged, got %q", body)
	}
	dark := read(base + "page.html?theme=dark")
	if !strings.HasPrefix(dark, "<html><head><style data-miko-theme>:root{color-scheme:dark;") || !strings.HasSuffix(dark, "</style></head><body>hi</body></html>") {
		t.Fatalf("expected the dark theme in the head, got %q", dark)
	}
	if light := read(base + "page.html?theme=light"); !strings.Contains(light, "color-scheme:light;") {
		t.Fatalf("expected the light theme, got %q", light)
	}
	if body := read(base + "page.html?theme=neon"); body != "<html><head></head><body>hi</body></html>" {
		t.Fatalf("expected an unknown theme to leave the page unchanged, got %q", body)
	}
	if body := read(base + "notes.txt?theme=dark"); body != "<head></head>" {
		t.Fatalf("expected other files unchanged, got %q", body)
	}
}
