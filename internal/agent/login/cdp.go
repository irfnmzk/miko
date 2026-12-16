package login

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/coder/websocket"
)

const cdpReadLimit = 64 << 20

type target struct {
	Type         string `json:"type"`
	URL          string `json:"url"`
	WebSocketURL string `json:"webSocketDebuggerUrl"`
}

type cdpConnection struct {
	socket *websocket.Conn
	nextID int
}

type cdpReply struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func pages(ctx context.Context, debugPort string) ([]target, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+debugPort+"/json/list", nil)
	if err != nil {
		return nil, fmt.Errorf("list browser pages: %w", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("list browser pages: %w", err)
	}
	defer response.Body.Close()
	var targets []target
	if err := json.NewDecoder(response.Body).Decode(&targets); err != nil {
		return nil, fmt.Errorf("read browser pages: %w", err)
	}
	found := []target{}
	for _, each := range targets {
		if each.Type == "page" && strings.HasPrefix(each.URL, "http") {
			found = append(found, each)
		}
	}
	return found, nil
}

func connect(ctx context.Context, page target) (*cdpConnection, error) {
	socket, _, err := websocket.Dial(ctx, page.WebSocketURL, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to the browser page: %w", err)
	}
	socket.SetReadLimit(cdpReadLimit)
	return &cdpConnection{socket: socket}, nil
}

func (connection *cdpConnection) close() {
	connection.socket.Close(websocket.StatusNormalClosure, "")
}

func (connection *cdpConnection) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	connection.nextID++
	id := connection.nextID
	message, err := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", method, err)
	}
	if err := connection.socket.Write(ctx, websocket.MessageText, message); err != nil {
		return nil, fmt.Errorf("send %s: %w", method, err)
	}
	for {
		_, data, err := connection.socket.Read(ctx)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", method, err)
		}
		var reply cdpReply
		if json.Unmarshal(data, &reply) != nil || reply.ID != id {
			continue
		}
		if reply.Error != nil {
			return nil, errors.New(method + ": " + reply.Error.Message)
		}
		return reply.Result, nil
	}
}

func (connection *cdpConnection) evaluate(ctx context.Context, expression string, destination any) error {
	result, err := connection.call(ctx, "Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true})
	if err != nil {
		return err
	}
	var evaluated struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(result, &evaluated); err != nil {
		return fmt.Errorf("read page answer: %w", err)
	}
	if evaluated.ExceptionDetails != nil {
		return errors.New("page script failed: " + evaluated.ExceptionDetails.Text)
	}
	return json.Unmarshal(evaluated.Result.Value, destination)
}

func (connection *cdpConnection) insertText(ctx context.Context, text string) error {
	_, err := connection.call(ctx, "Input.insertText", map[string]any{"text": text})
	return err
}

func (connection *cdpConnection) pressEnter(ctx context.Context) error {
	for _, kind := range []string{"keyDown", "keyUp"} {
		params := map[string]any{"type": kind, "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13}
		if kind == "keyDown" {
			params["text"] = "\r"
		}
		if _, err := connection.call(ctx, "Input.dispatchKeyEvent", params); err != nil {
			return err
		}
	}
	return nil
}
