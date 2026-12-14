package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
)

var ErrConnectionClosed = errors.New("acp connection closed")

type Handler interface {
	HandleNotification(method string, params json.RawMessage)
	HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error)
}

type RemoteError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (remoteError *RemoteError) Error() string {
	if len(remoteError.Data) > 0 {
		return fmt.Sprintf("acp error %d: %s (%s)", remoteError.Code, remoteError.Message, remoteError.Data)
	}
	return fmt.Sprintf("acp error %d: %s", remoteError.Code, remoteError.Message)
}

type envelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RemoteError    `json:"error,omitempty"`
}

type Connection struct {
	writer  io.Writer
	handler Handler
	writing sync.Mutex
	waiting sync.Mutex
	nextID  int64
	pending map[string]chan envelope
	closed  chan struct{}
}

func NewConnection(writer io.Writer, handler Handler) *Connection {
	return &Connection{
		writer:  writer,
		handler: handler,
		pending: map[string]chan envelope{},
		closed:  make(chan struct{}),
	}
}

func (connection *Connection) Serve(reader io.Reader) error {
	lines := bufio.NewReaderSize(reader, 1<<20)
	for {
		line, err := lines.ReadBytes('\n')
		if len(line) > 0 {
			connection.dispatch(line)
		}
		if err != nil {
			connection.shutDown()
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("read acp stream: %w", err)
		}
	}
}

func (connection *Connection) Done() <-chan struct{} {
	return connection.closed
}

func (connection *Connection) Call(ctx context.Context, method string, params any, result any) error {
	id, reply := connection.register()
	defer connection.unregister(id)
	if err := connection.write(envelope{JSONRPC: "2.0", ID: json.RawMessage(id), Method: method, Params: mustMarshal(params)}); err != nil {
		return err
	}
	select {
	case response := <-reply:
		if response.Error != nil {
			return response.Error
		}
		if result == nil || len(response.Result) == 0 {
			return nil
		}
		if err := json.Unmarshal(response.Result, result); err != nil {
			return fmt.Errorf("decode %s result: %w", method, err)
		}
		return nil
	case <-connection.closed:
		return ErrConnectionClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (connection *Connection) Notify(method string, params any) error {
	return connection.write(envelope{JSONRPC: "2.0", Method: method, Params: mustMarshal(params)})
}

func (connection *Connection) dispatch(line []byte) {
	var message envelope
	if err := json.Unmarshal(line, &message); err != nil {
		return
	}
	switch {
	case message.Method != "" && len(message.ID) > 0:
		go connection.answer(message)
	case message.Method != "":
		connection.handler.HandleNotification(message.Method, message.Params)
	case len(message.ID) > 0:
		connection.deliver(message)
	}
}

func (connection *Connection) answer(request envelope) {
	result, err := connection.handler.HandleRequest(context.Background(), request.Method, request.Params)
	response := envelope{JSONRPC: "2.0", ID: request.ID}
	if err != nil {
		response.Error = &RemoteError{Code: -32603, Message: err.Error()}
	} else {
		response.Result = resultOrEmptyObject(result)
	}
	connection.write(response)
}

func (connection *Connection) register() (string, chan envelope) {
	connection.waiting.Lock()
	defer connection.waiting.Unlock()
	connection.nextID++
	id := strconv.FormatInt(connection.nextID, 10)
	reply := make(chan envelope, 1)
	connection.pending[id] = reply
	return id, reply
}

func (connection *Connection) unregister(id string) {
	connection.waiting.Lock()
	defer connection.waiting.Unlock()
	delete(connection.pending, id)
}

func (connection *Connection) deliver(response envelope) {
	connection.waiting.Lock()
	reply, found := connection.pending[string(response.ID)]
	connection.waiting.Unlock()
	if found {
		reply <- response
	}
}

func (connection *Connection) write(message envelope) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode acp message: %w", err)
	}
	connection.writing.Lock()
	defer connection.writing.Unlock()
	if _, err := connection.writer.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("write acp message: %w", err)
	}
	return nil
}

func (connection *Connection) shutDown() {
	connection.waiting.Lock()
	defer connection.waiting.Unlock()
	select {
	case <-connection.closed:
	default:
		close(connection.closed)
	}
}

func resultOrEmptyObject(result any) json.RawMessage {
	if result == nil {
		return json.RawMessage("{}")
	}
	return mustMarshal(result)
}

func mustMarshal(value any) json.RawMessage {
	if value == nil {
		return nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("encode acp params: %v", err))
	}
	return encoded
}
