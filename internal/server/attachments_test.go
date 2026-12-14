package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func newAttachmentServer(t *testing.T) *httptest.Server {
	t.Helper()
	directory := t.TempDir()
	database, err := store.Open(filepath.Join(directory, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	hub := NewHub()
	sessions := session.NewService(session.Options{Store: database, Publisher: hub, AttachmentsRoot: filepath.Join(directory, "attachments")})
	httpServer := httptest.NewServer(New(Dependencies{Sessions: sessions, Hub: hub, Tools: http.NotFoundHandler()}))
	t.Cleanup(httpServer.Close)
	return httpServer
}

func uploadFile(t *testing.T, httpServer *httptest.Server, name string, mimeType string, content string) api.Attachment {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPost, httpServer.URL+"/api/attachments?name="+name, strings.NewReader(content))
	request.Header.Set("Content-Type", mimeType)
	request.Header.Set("Origin", httpServer.URL)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", response.StatusCode)
	}
	var attachment api.Attachment
	json.NewDecoder(response.Body).Decode(&attachment)
	return attachment
}

func download(t *testing.T, httpServer *httptest.Server, id string) (*http.Response, string) {
	t.Helper()
	response, err := http.Get(httpServer.URL + "/api/attachments/" + id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response, string(body)
}

func TestAnUploadedFileDownloadsUnderItsOwnName(t *testing.T) {
	httpServer := newAttachmentServer(t)

	attachment := uploadFile(t, httpServer, "page.html", "text/html", "<script>alert(1)</script>")
	response, body := download(t, httpServer, attachment.ID)

	if attachment.Name != "page.html" || attachment.Size != 25 || body != "<script>alert(1)</script>" {
		t.Fatalf("unexpected attachment %+v with body %q", attachment, body)
	}
	if response.Header.Get("Content-Type") != "application/octet-stream" || response.Header.Get("Content-Disposition") != `attachment; filename=page.html` {
		t.Fatalf("expected a download, got %v", response.Header)
	}
}

func TestAnUploadedImageIsShownInline(t *testing.T) {
	httpServer := newAttachmentServer(t)

	attachment := uploadFile(t, httpServer, "shot.png", "image/png", "png-bytes")
	response, _ := download(t, httpServer, attachment.ID)

	if response.Header.Get("Content-Type") != "image/png" || response.Header.Get("Content-Disposition") != "" {
		t.Fatalf("expected an inline image, got %v", response.Header)
	}
}
