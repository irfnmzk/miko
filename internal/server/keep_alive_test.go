package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func startKeepAliveHub(t *testing.T) (*Hub, string) {
	t.Helper()
	hub := NewHub()
	hub.keepAliveEvery = 20 * time.Millisecond
	hub.keepAliveTimeout = 100 * time.Millisecond
	server := httptest.NewServer(http.HandlerFunc(hub.ServeWebSocket))
	t.Cleanup(server.Close)
	return hub, "ws" + strings.TrimPrefix(server.URL, "http")
}

func (hub *Hub) clientCount() int {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	return len(hub.clients)
}

func waitUntil(t *testing.T, condition func() bool, failure string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal(failure)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestTheHubPingsAnOpenWindowSoQuietConnectionsStayOpen(t *testing.T) {
	_, url := startKeepAliveHub(t)
	var pings atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	socket, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		OnPingReceived: func(context.Context, []byte) bool {
			pings.Add(1)
			return true
		},
	})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer socket.CloseNow()
	go socket.Read(ctx)

	waitUntil(t, func() bool { return pings.Load() >= 3 }, "expected the hub to keep pinging the window")
}

func TestTheHubDropsAWindowThatStopsAnsweringPings(t *testing.T) {
	hub, url := startKeepAliveHub(t)
	socket, _, err := websocket.Dial(context.Background(), url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer socket.CloseNow()
	waitUntil(t, func() bool { return hub.clientCount() == 1 }, "expected the window to subscribe")

	waitUntil(t, func() bool { return hub.clientCount() == 0 }, "expected the silent window to be dropped")
}
