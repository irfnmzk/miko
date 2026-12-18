package cdp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	eventBuffer   = 256
	discoverLimit = 5 * time.Second
)

var ErrClosed = errors.New("the browser connection is closed")

type Dial func(ctx context.Context, network string, address string) (net.Conn, error)

type Event struct {
	Method    string          `json:"method"`
	Params    json.RawMessage `json:"params"`
	SessionID string          `json:"sessionId"`
}

type message struct {
	ID        int64  `json:"id"`
	Method    string `json:"method"`
	Params    any    `json:"params"`
	SessionID string `json:"sessionId,omitempty"`
}

type incoming struct {
	ID        int64           `json:"id"`
	Method    string          `json:"method"`
	Params    json.RawMessage `json:"params"`
	SessionID string          `json:"sessionId"`
	Result    json.RawMessage `json:"result"`
	Error     *callError      `json:"error"`
}

type callError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type reply struct {
	result json.RawMessage
	err    error
}

type Conn struct {
	socket  *websocket.Conn
	writing sync.Mutex
	mutex   sync.Mutex
	nextID  int64
	waiting map[int64]chan reply
	queue   []Event
	queued  chan struct{}
	events  chan Event
	closed  chan struct{}
	once    sync.Once
}

func Connect(ctx context.Context, dial Dial, address string) (*Conn, error) {
	client := &http.Client{Transport: &http.Transport{DialContext: dial}, Timeout: discoverLimit}
	socketURL, err := browserSocket(ctx, client, address)
	if err != nil {
		return nil, err
	}
	socket, _, err := websocket.Dial(ctx, socketURL, &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		return nil, fmt.Errorf("connect to the browser: %w", err)
	}
	socket.SetReadLimit(-1)
	conn := &Conn{socket: socket, waiting: map[int64]chan reply{}, queued: make(chan struct{}, 1), events: make(chan Event, eventBuffer), closed: make(chan struct{})}
	go conn.read()
	go conn.deliver()
	return conn, nil
}

func browserSocket(ctx context.Context, client *http.Client, address string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/json/version", nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("reach the browser: %w", err)
	}
	defer response.Body.Close()
	var version struct {
		Socket string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(response.Body).Decode(&version); err != nil || version.Socket == "" {
		return "", errors.New("the browser didn't say where to connect")
	}
	return version.Socket, nil
}

func (conn *Conn) Events() <-chan Event {
	return conn.events
}

func (conn *Conn) Done() <-chan struct{} {
	return conn.closed
}

func (conn *Conn) Close() {
	conn.once.Do(func() {
		conn.socket.Close(websocket.StatusNormalClosure, "")
		close(conn.closed)
	})
}

func (conn *Conn) Call(ctx context.Context, sessionID string, method string, params any, result any) error {
	answer := make(chan reply, 1)
	conn.mutex.Lock()
	conn.nextID++
	id := conn.nextID
	conn.waiting[id] = answer
	conn.mutex.Unlock()
	defer conn.forget(id)
	if err := conn.send(ctx, message{ID: id, Method: method, Params: params, SessionID: sessionID}); err != nil {
		return err
	}
	select {
	case got := <-answer:
		if got.err != nil || result == nil {
			return got.err
		}
		return json.Unmarshal(got.result, result)
	case <-conn.closed:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (conn *Conn) send(ctx context.Context, outgoing message) error {
	if outgoing.Params == nil {
		outgoing.Params = struct{}{}
	}
	encoded, err := json.Marshal(outgoing)
	if err != nil {
		return err
	}
	conn.writing.Lock()
	defer conn.writing.Unlock()
	if err := conn.socket.Write(ctx, websocket.MessageText, encoded); err != nil {
		conn.Close()
		return fmt.Errorf("send %s: %w", outgoing.Method, err)
	}
	return nil
}

func (conn *Conn) forget(id int64) {
	conn.mutex.Lock()
	defer conn.mutex.Unlock()
	delete(conn.waiting, id)
}

func (conn *Conn) read() {
	defer conn.Close()
	for {
		_, data, err := conn.socket.Read(context.Background())
		if err != nil {
			return
		}
		var got incoming
		if json.Unmarshal(data, &got) != nil {
			continue
		}
		if got.ID != 0 {
			conn.answer(got)
			continue
		}
		conn.enqueue(Event{Method: got.Method, Params: got.Params, SessionID: got.SessionID})
	}
}

func (conn *Conn) enqueue(event Event) {
	conn.mutex.Lock()
	conn.queue = append(conn.queue, event)
	conn.mutex.Unlock()
	select {
	case conn.queued <- struct{}{}:
	default:
	}
}

func (conn *Conn) deliver() {
	for {
		select {
		case <-conn.queued:
		case <-conn.closed:
			return
		}
		for {
			conn.mutex.Lock()
			if len(conn.queue) == 0 {
				conn.mutex.Unlock()
				break
			}
			next := conn.queue[0]
			conn.queue = conn.queue[1:]
			conn.mutex.Unlock()
			select {
			case conn.events <- next:
			case <-conn.closed:
				return
			}
		}
	}
}

func (conn *Conn) answer(got incoming) {
	conn.mutex.Lock()
	waiting := conn.waiting[got.ID]
	conn.mutex.Unlock()
	if waiting == nil {
		return
	}
	if got.Error != nil {
		waiting <- reply{err: fmt.Errorf("browser: %s", got.Error.Message)}
		return
	}
	waiting <- reply{result: got.Result}
}
