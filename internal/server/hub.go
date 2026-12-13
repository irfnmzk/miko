package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/api"
)

const clientBacklog = 256

type Hub struct {
	mutex   sync.Mutex
	clients map[chan []byte]struct{}
}

var allowedOrigins = []string{"localhost:*", "127.0.0.1:*"}

func NewHub() *Hub {
	return &Hub{clients: map[chan []byte]struct{}{}}
}

func (hub *Hub) Publish(event api.Event) {
	encoded, err := json.Marshal(event)
	if err != nil {
		return
	}
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	for outbox := range hub.clients {
		select {
		case outbox <- encoded:
		default:
		}
	}
}

func (hub *Hub) ServeWebSocket(writer http.ResponseWriter, request *http.Request) {
	socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{
		OriginPatterns: allowedOrigins,
	})
	if err != nil {
		return
	}
	defer socket.CloseNow()
	outbox := hub.subscribe()
	defer hub.unsubscribe(outbox)
	ctx := socket.CloseRead(request.Context())
	for {
		select {
		case encoded := <-outbox:
			if err := writeWithTimeout(ctx, socket, encoded); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func writeWithTimeout(ctx context.Context, socket *websocket.Conn, encoded []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return socket.Write(ctx, websocket.MessageText, encoded)
}

func (hub *Hub) subscribe() chan []byte {
	outbox := make(chan []byte, clientBacklog)
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	hub.clients[outbox] = struct{}{}
	return outbox
}

func (hub *Hub) unsubscribe(outbox chan []byte) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	delete(hub.clients, outbox)
}
