package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func newFakeScreen(t *testing.T) *httptest.Server {
	t.Helper()
	screen := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("token") != "secret-token" {
			http.Error(writer, "bad token", http.StatusForbidden)
			return
		}
		socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{Subprotocols: []string{"binary"}})
		if err != nil {
			return
		}
		defer socket.CloseNow()
		socket.Write(request.Context(), websocket.MessageBinary, []byte("RFB 003.008\n"))
		for {
			kind, data, err := socket.Read(request.Context())
			if err != nil {
				return
			}
			socket.Write(request.Context(), kind, append([]byte("echo "), data...))
		}
	}))
	t.Cleanup(screen.Close)
	return screen
}

func newScreenServer(t *testing.T, finder ScreenFinder) string {
	t.Helper()
	server := httptest.NewServer(New(Dependencies{Hub: NewHub(), Tools: http.NotFoundHandler(), Screens: finder}))
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "http", "ws", 1)
}

func TestTheScreenIsRelayedBothWaysWithoutShowingItsToken(t *testing.T) {
	screen := newFakeScreen(t)
	var askedFor string
	base := newScreenServer(t, func(_ context.Context, botID string) (ScreenTarget, error) {
		askedFor = botID
		return ScreenTarget{URL: strings.Replace(screen.URL, "http", "ws", 1) + "/websockify?token=secret-token"}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	viewer, response, err := websocket.Dial(ctx, base+"/api/bots/bot1/screen", &websocket.DialOptions{Subprotocols: []string{"binary"}})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer viewer.CloseNow()
	_, banner, _ := viewer.Read(ctx)
	viewer.Write(ctx, websocket.MessageBinary, []byte("click"))
	_, echoed, _ := viewer.Read(ctx)

	if askedFor != "bot1" || string(banner) != "RFB 003.008\n" || string(echoed) != "echo click" {
		t.Fatalf("unexpected relay: bot %q, banner %q, echo %q", askedFor, banner, echoed)
	}
	if response.Header.Get("Sec-WebSocket-Protocol") != "binary" || strings.Contains(response.Header.Get("Location"), "secret") {
		t.Fatalf("unexpected handshake headers %v", response.Header)
	}
}

func TestAScreenThatCannotStartIsReportedBeforeUpgrading(t *testing.T) {
	base := newScreenServer(t, func(context.Context, string) (ScreenTarget, error) {
		return ScreenTarget{}, errors.New("Docker is installed but not running")
	})

	response, err := http.Get(strings.Replace(base, "ws", "http", 1) + "/api/bots/bot1/screen")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 400 {
		t.Fatalf("expected an error status, got %d", response.StatusCode)
	}
}

func TestOtherWebsitesCannotWatchABotsScreen(t *testing.T) {
	screen := newFakeScreen(t)
	base := newScreenServer(t, func(context.Context, string) (ScreenTarget, error) {
		return ScreenTarget{URL: strings.Replace(screen.URL, "http", "ws", 1) + "/websockify?token=secret-token"}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, _, err := websocket.Dial(ctx, base+"/api/bots/bot1/screen", &websocket.DialOptions{
		Subprotocols: []string{"binary"},
		HTTPHeader:   http.Header{"Origin": []string{"https://evil.example"}},
	})

	if err == nil {
		t.Fatal("expected a foreign origin to be refused")
	}
}
