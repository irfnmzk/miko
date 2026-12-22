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

type PublishListener func(event api.Event, memberIDs []string)

type Hub struct {
	mutex            sync.Mutex
	clients          map[chan []byte]string
	focused          map[chan []byte]bool
	audience         AudienceFinder
	listeners        []PublishListener
	keepAliveEvery   time.Duration
	keepAliveTimeout time.Duration
}

type presenceMessage struct {
	Type    string `json:"type"`
	Focused bool   `json:"focused"`
}

var allowedOrigins = []string{"localhost:*", "127.0.0.1:*"}

func NewHub() *Hub {
	return &Hub{
		clients:          map[chan []byte]string{},
		focused:          map[chan []byte]bool{},
		keepAliveEvery:   defaultKeepAliveEvery,
		keepAliveTimeout: defaultKeepAliveTimeout,
	}
}

func (hub *Hub) OnPublish(listener PublishListener) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	hub.listeners = append(hub.listeners, listener)
}

func (hub *Hub) Watching(memberID string) bool {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	for outbox, focused := range hub.focused {
		if focused && hub.clients[outbox] == memberID {
			return true
		}
	}
	return false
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
	hub.tellListeners(event, memberIDs)
	hub.send(event, func(memberID string) bool { return containsMember(memberIDs, memberID) })
}

func (hub *Hub) PublishTo(memberID string, event api.Event) {
	if audience := hub.currentAudience(); audience != nil {
		audience.Saw(event)
	}
	hub.send(event, func(clientMember string) bool { return clientMember == memberID })
}

func (hub *Hub) tellListeners(event api.Event, memberIDs []string) {
	hub.mutex.Lock()
	listeners := append([]PublishListener{}, hub.listeners...)
	hub.mutex.Unlock()
	for _, listener := range listeners {
		listener(event, memberIDs)
	}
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
	ctx, cancel := context.WithCancel(request.Context())
	defer cancel()
	go hub.readPresence(ctx, cancel, socket, outbox)
	go hub.keepAlive(ctx, cancel, socket)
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

func (hub *Hub) readPresence(ctx context.Context, cancel context.CancelFunc, socket *websocket.Conn, outbox chan []byte) {
	defer cancel()
	for {
		_, data, err := socket.Read(ctx)
		if err != nil {
			return
		}
		var message presenceMessage
		if json.Unmarshal(data, &message) == nil && message.Type == "presence" {
			hub.setFocused(outbox, message.Focused)
		}
	}
}

func (hub *Hub) setFocused(outbox chan []byte, focused bool) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()
	if _, connected := hub.clients[outbox]; connected {
		hub.focused[outbox] = focused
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
	delete(hub.focused, outbox)
}

func (hub *Hub) DeliverNotice(memberID string, notice api.PushNotice) {
	hub.PublishTo(memberID, api.Event{Type: api.EventNotice, Notice: &notice})
}
