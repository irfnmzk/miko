package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func guardedStatus(t *testing.T, listen string, method string, host string, headers map[string]string) int {
	t.Helper()
	handler := newGuard(listen, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(method, "http://"+host+"/api/sessions", nil)
	request.Host = host
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestTheGuardAllowsTheAppItself(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		host    string
		headers map[string]string
	}{
		{"same origin write", http.MethodPost, "127.0.0.1:7420", map[string]string{"Origin": "http://127.0.0.1:7420"}},
		{"dev proxy write", http.MethodPost, "localhost:5173", map[string]string{"Origin": "http://localhost:5173"}},
		{"command line client", http.MethodPost, "127.0.0.1:7420", nil},
		{"read from anywhere local", http.MethodGet, "localhost:7420", map[string]string{"Origin": "null"}},
	}
	for _, tc := range cases {
		if status := guardedStatus(t, "127.0.0.1:7420", tc.method, tc.host, tc.headers); status != http.StatusNoContent {
			t.Errorf("%s: expected it through, got %d", tc.name, status)
		}
	}
}

func TestTheGuardRefusesOtherSitesAndRebinding(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		host    string
		headers map[string]string
		want    int
	}{
		{"another site", http.MethodPost, "127.0.0.1:7420", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		{"sandboxed preview", http.MethodPost, "127.0.0.1:7420", map[string]string{"Origin": "null"}, http.StatusForbidden},
		{"form without origin", http.MethodPost, "127.0.0.1:7420", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"dns rebinding", http.MethodGet, "evil.example:7420", nil, http.StatusMisdirectedRequest},
	}
	for _, tc := range cases {
		if status := guardedStatus(t, "127.0.0.1:7420", tc.method, tc.host, tc.headers); status != tc.want {
			t.Errorf("%s: expected %d, got %d", tc.name, tc.want, status)
		}
	}
}

func TestTheListenHostIsAllowed(t *testing.T) {
	status := guardedStatus(t, "100.64.0.5:7420", http.MethodPost, "100.64.0.5:7420", map[string]string{"Origin": "http://100.64.0.5:7420"})

	if status != http.StatusNoContent {
		t.Fatalf("expected the listen host to be allowed, got %d", status)
	}
}
