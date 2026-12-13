//go:build unix

package server

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRawFilesAreServedSandboxedFromTheSessionFolder(t *testing.T) {
	httpServer, created := newTerminalServer(t)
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
