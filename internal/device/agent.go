package device

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

const (
	firstRetry = time.Second
	lastRetry  = 30 * time.Second
	dialLimit  = 15 * time.Second
)

var ErrForgotten = errors.New("the server no longer knows this device")

type Link struct {
	Server    string
	Token     string
	ServerKey string
}

type Agent struct {
	link     Link
	config   ServerConfig
	onStatus func(connected bool)
}

func NewAgent(link Link, hostKey ssh.Signer, runtime string, onStatus func(connected bool)) (*Agent, error) {
	serverKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(link.ServerKey))
	if err != nil {
		return nil, fmt.Errorf("read the server's key: %w", err)
	}
	if onStatus == nil {
		onStatus = func(bool) {}
	}
	return &Agent{link: link, config: ServerConfig{HostKey: hostKey, ServerKey: serverKey, Runtime: runtime}, onStatus: onStatus}, nil
}

func (agent *Agent) Run(ctx context.Context) error {
	wait := firstRetry
	for ctx.Err() == nil {
		served, err := agent.serveOnce(ctx)
		if errors.Is(err, ErrForgotten) {
			return err
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("device connection: %v", err)
		}
		if served {
			wait = firstRetry
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
		wait = min(wait*2, lastRetry)
	}
	return ctx.Err()
}

func (agent *Agent) serveOnce(ctx context.Context) (bool, error) {
	socket, err := agent.dial(ctx)
	if err != nil {
		return false, err
	}
	defer socket.CloseNow()
	socket.SetReadLimit(-1)
	agent.onStatus(true)
	defer agent.onStatus(false)
	connection := websocket.NetConn(ctx, socket, websocket.MessageBinary)
	Serve(ctx, connection, agent.config)
	return true, nil
}

func (agent *Agent) dial(ctx context.Context) (*websocket.Conn, error) {
	address, err := connectAddress(agent.link.Server)
	if err != nil {
		return nil, err
	}
	dialContext, cancel := context.WithTimeout(ctx, dialLimit)
	defer cancel()
	header := http.Header{}
	header.Set("Authorization", "Bearer "+agent.link.Token)
	socket, response, err := websocket.Dial(dialContext, address, &websocket.DialOptions{HTTPHeader: header})
	if response != nil && response.StatusCode == http.StatusUnauthorized {
		return nil, ErrForgotten
	}
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", agent.link.Server, err)
	}
	return socket, nil
}

func connectAddress(server string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(server, "/"))
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("read server address %q", server)
	}
	switch parsed.Scheme {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	default:
		return "", fmt.Errorf("server address %q must start with http or https", server)
	}
	parsed.Path = "/api/devices/connect"
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}
