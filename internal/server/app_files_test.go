package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func serveAppFile(t *testing.T, path string) *http.Response {
	t.Helper()
	server := &Server{userInterface: fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html>")},
		"sw.js":                {Data: []byte("self.addEventListener('fetch', () => {});")},
		"manifest.webmanifest": {Data: []byte(`{"name":"miko"}`)},
	}}
	recorder := httptest.NewRecorder()
	server.serveInterface(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder.Result()
}

func TestTheServiceWorkerIsCheckedOnEveryLoad(t *testing.T) {
	response := serveAppFile(t, "/sw.js")

	if response.Header.Get("Cache-Control") != "no-cache" || response.Header.Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("unexpected headers %v", response.Header)
	}
}

func TestTheManifestHasItsOwnContentTypeAndIsCheckedOnEveryLoad(t *testing.T) {
	response := serveAppFile(t, "/manifest.webmanifest")

	if response.Header.Get("Cache-Control") != "no-cache" || response.Header.Get("Content-Type") != "application/manifest+json" {
		t.Fatalf("unexpected headers %v", response.Header)
	}
}
