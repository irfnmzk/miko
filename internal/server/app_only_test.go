package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

type desktopServer struct {
	handler http.Handler
	auth    *auth.Service
	store   *store.Store
}

func newDesktopServer(t *testing.T) desktopServer {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	hub := NewHub()
	service := auth.NewService(auth.Options{Store: database})
	handler := New(Dependencies{
		ListenAddress: "127.0.0.1:7420",
		AllowedHosts:  []string{"desk.tail.ts.net"},
		Auth:          service,
		Members:       member.NewService(member.Options{Store: database, Publisher: hub}),
		Store:         database,
		Hub:           hub,
		Hosting:       api.Hosting{Mode: api.HostingDesktop, Devices: true, PhoneSharing: true},
	})
	return desktopServer{handler: handler, auth: service, store: database}
}

func (desktop desktopServer) appCode(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	windowCode, _, _ := desktop.auth.NewPairingCode(ctx)
	if _, err := desktop.auth.Pair(ctx, windowCode, "miko desktop"); err != nil {
		t.Fatalf("pair the window: %v", err)
	}
	owner, _ := desktop.store.WorkspaceOwner(ctx)
	code, _, err := desktop.auth.NewAppCode(ctx, owner.ID)
	if err != nil {
		t.Fatalf("new app code: %v", err)
	}
	return code
}

func awayRequest(method string, path string, body string) *http.Request {
	request := httptest.NewRequest(method, "http://desk.tail.ts.net:7420"+path, strings.NewReader(body))
	away := &net.TCPAddr{IP: net.ParseIP("100.1.2.3"), Port: 7420}
	return request.WithContext(context.WithValue(request.Context(), http.LocalAddrContextKey, away))
}

func serve(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestABrowserOnTheTailnetGetsTheOpenInAppPage(t *testing.T) {
	desktop := newDesktopServer(t)
	response := serve(desktop.handler, awayRequest(http.MethodGet, "/", ""))
	if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), "Open this in the miko app") {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestABrowserOnTheTailnetCannotPair(t *testing.T) {
	desktop := newDesktopServer(t)
	code := desktop.appCode(t)
	response := serve(desktop.handler, awayRequest(http.MethodPost, "/api/auth/pair", `{"code":"`+code+`"}`))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestTheAppPairsOverTheTailnetAndThenUsesTheApiWithItsToken(t *testing.T) {
	desktop := newDesktopServer(t)
	code := desktop.appCode(t)
	pairing := awayRequest(http.MethodPost, "/api/auth/pair", `{"code":"`+code+`","name":"miko app on Android"}`)
	pairing.Header.Set(clientHeader, appClient)
	paired := serve(desktop.handler, pairing)
	if paired.Code != http.StatusOK {
		t.Fatalf("pair: status = %d, body = %q", paired.Code, paired.Body.String())
	}
	if len(paired.Result().Cookies()) != 0 {
		t.Fatal("the app got a cookie instead of only a token")
	}
	var answer api.AppPairing
	if err := json.Unmarshal(paired.Body.Bytes(), &answer); err != nil || answer.Token == "" {
		t.Fatalf("no token in %q", paired.Body.String())
	}
	sessions := awayRequest(http.MethodGet, "/api/auth/sessions", "")
	sessions.Header.Set("Authorization", "Bearer "+answer.Token)
	if response := serve(desktop.handler, sessions); response.Code != http.StatusOK {
		t.Fatalf("api: status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestAWrongTokenIsNotSignedIn(t *testing.T) {
	desktop := newDesktopServer(t)
	request := awayRequest(http.MethodGet, "/api/auth/sessions", "")
	request.Header.Set("Authorization", "Bearer not-a-token")
	if response := serve(desktop.handler, request); response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestAnAppCodeIsRefusedFromABrowserOnThisPC(t *testing.T) {
	desktop := newDesktopServer(t)
	code := desktop.appCode(t)
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7420/api/auth/pair", strings.NewReader(`{"code":"`+code+`"}`))
	if response := serve(desktop.handler, request); response.Code == http.StatusOK {
		t.Fatal("a browser on this PC paired with an app code")
	}
}
