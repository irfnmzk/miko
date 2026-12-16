package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
)

const clientBacklog = 256

type AudienceFinder interface {
	Of(event api.Event) (everyone bool, memberIDs []string)
	Saw(event api.Event)
}

type Hub struct {
	mutex    sync.Mutex
	clients  map[chan []byte]string
	audience AudienceFinder
}

var allowedOrigins = []string{"localhost:*", "127.0.0.1:*"}

func NewHub() *Hub {
	return &Hub{clients: map[chan []byte]string{}}
}

func (hub *Hub) SetAudience(audience AudienceFinder) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	hub.audience = audience
}

func (hub *Hub) Publish(event api.Event) {
	everyone, memberIDs := hub.audienceOf(event)
	if everyone {
		hub.send(event, func(string) bool { return true })
		return
	}
	hub.send(event, func(memberID string) bool { return containsMember(memberIDs, memberID) })
}

func (hub *Hub) PublishTo(memberID string, event api.Event) {
	if audience := hub.currentAudience(); audience != nil {
		audience.Saw(event)
	}
	hub.send(event, func(clientMember string) bool { return clientMember == memberID })
}

func (hub *Hub) audienceOf(event api.Event) (bool, []string) {
	audience := hub.currentAudience()
	if audience == nil {
		return true, nil
	}
	return audience.Of(event)
}

func (hub *Hub) currentAudience() AudienceFinder {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	return hub.audience
}

func (hub *Hub) send(event api.Event, wanted func(memberID string) bool) {
	encoded, err := json.Marshal(event)
	if err != nil {
		return
	}
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	for outbox, memberID := range hub.clients {
		if !wanted(memberID) {
			continue
		}
		select {
		case outbox <- encoded:
		default:
		}
	}
}

func containsMember(memberIDs []string, wanted string) bool {
	for _, memberID := range memberIDs {
		if memberID == wanted {
			return true
		}
	}
	return false
}

func (hub *Hub) ServeWebSocket(writer http.ResponseWriter, request *http.Request) {
	socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{
		OriginPatterns: allowedOrigins,
	})
	if err != nil {
		return
	}
	defer socket.CloseNow()
	outbox := hub.subscribe(member.CurrentID(request.Context()))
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

func (hub *Hub) subscribe(memberID string) chan []byte {
	outbox := make(chan []byte, clientBacklog)
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	hub.clients[outbox] = memberID
	return outbox
}

func (hub *Hub) unsubscribe(outbox chan []byte) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	delete(hub.clients, outbox)
}
