package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func guardedStatus(t *testing.T, listen string, method string, host string, headers map[string]string) int {
	t.Helper()
	return guardedStatusWithHosts(t, listen, nil, method, host, headers)
}

func guardedStatusWithHosts(t *testing.T, listen string, extraHosts []string, method string, host string, headers map[string]string) int {
	t.Helper()
	handler := newGuard(listen, extraHosts, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}), noHosts)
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

func TestAnAllowedHostSuchAsATailscaleNameReachesTheApp(t *testing.T) {
	hosts := []string{" Box.tail1234.ts.net "}
	origin := map[string]string{"Origin": "https://box.tail1234.ts.net"}

	read := guardedStatusWithHosts(t, "127.0.0.1:7420", hosts, http.MethodGet, "box.tail1234.ts.net", nil)
	write := guardedStatusWithHosts(t, "127.0.0.1:7420", hosts, http.MethodPost, "box.tail1234.ts.net", origin)
	other := guardedStatusWithHosts(t, "127.0.0.1:7420", hosts, http.MethodGet, "evil.example", nil)

	if read != http.StatusNoContent || write != http.StatusNoContent {
		t.Fatalf("expected the allowed host through, got %d and %d", read, write)
	}
	if other != http.StatusMisdirectedRequest {
		t.Fatalf("expected other hosts refused, got %d", other)
	}
}

func TestAnAllowedHostStillRefusesCrossOriginWrites(t *testing.T) {
	hosts := []string{"box.tail1234.ts.net"}
	origin := map[string]string{"Origin": "https://evil.example"}

	status := guardedStatusWithHosts(t, "127.0.0.1:7420", hosts, http.MethodPost, "box.tail1234.ts.net", origin)

	if status != http.StatusForbidden {
		t.Fatalf("expected a cross-origin write refused, got %d", status)
	}
}

func TestTheGuardAllowsTheTailnetNameOnlyWhileSharing(t *testing.T) {
	sharedHosts := []string{}
	handler := newGuard("127.0.0.1:7420", nil, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}), func() []string { return sharedHosts })
	status := func() int {
		request := httptest.NewRequest(http.MethodGet, "http://desk.tail.ts.net:7420/api/sessions", nil)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder.Code
	}
	if code := status(); code != http.StatusMisdirectedRequest {
		t.Fatalf("before sharing: status = %d", code)
	}
	sharedHosts = []string{"desk.tail.ts.net", "100.1.2.3"}
	if code := status(); code != http.StatusNoContent {
		t.Fatalf("while sharing: status = %d", code)
	}
}
