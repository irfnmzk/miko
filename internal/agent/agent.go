package agent

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/ssh"
)

const (
	Protocol       = 1
	ProtocolHeader = "Miko-Agent-Protocol"
	ImageHeader    = "Miko-Agent-Image"
	HostKeyHeader  = "Miko-Agent-Host-Key"
	ConnectPath    = "/api/computers/connect"
	JoinPath       = "/api/computers/join"

	firstRetry = time.Second
	lastRetry  = 30 * time.Second
	dialLimit  = 15 * time.Second

	leftoverOutputWait = 2 * time.Second
)

var (
	ErrForgotten = errors.New("miko no longer knows this computer")
	ErrRefused   = errors.New("miko refused this computer's version")
	ErrNoLimits  = errors.New("miko refused this computer: it runs without a CPU or memory limit")
)

type Link struct {
	Server     string `json:"server"`
	ComputerID string `json:"computerId"`
	Token      string `json:"token"`
	ServerKey  string `json:"serverKey"`
}

type Agent struct {
	link   Link
	image  string
	config ServerConfig
}

func New(link Link, hostKey ssh.Signer, image string) (*Agent, error) {
	serverKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(link.ServerKey))
	if err != nil {
		return nil, fmt.Errorf("read the server's key: %w", err)
	}
	return &Agent{link: link, image: image, config: ServerConfig{HostKey: hostKey, ServerKey: serverKey}}, nil
}

func (agent *Agent) Run(ctx context.Context) error {
	wait := firstRetry
	for ctx.Err() == nil {
		served, err := agent.serveOnce(ctx)
		if errors.Is(err, ErrForgotten) || errors.Is(err, ErrRefused) || errors.Is(err, ErrNoLimits) {
			return err
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("connection to miko: %v", err)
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
	log.Printf("connected to %s", agent.link.Server)
	connection := websocket.NetConn(ctx, socket, websocket.MessageBinary)
	Serve(ctx, connection, agent.config)
	return true, nil
}

func (agent *Agent) dial(ctx context.Context) (*websocket.Conn, error) {
	address, err := socketAddress(agent.link.Server, ConnectPath)
	if err != nil {
		return nil, err
	}
	dialContext, cancel := context.WithTimeout(ctx, dialLimit)
	defer cancel()
	header := versionHeader(agent.image)
	header.Set("Authorization", "Bearer "+agent.link.Token)
	header.Set(HostKeyHeader, PublicKey(agent.config.HostKey))
	socket, response, err := websocket.Dial(dialContext, address, &websocket.DialOptions{HTTPHeader: header})
	if response != nil && response.StatusCode == http.StatusUnauthorized {
		return nil, ErrForgotten
	}
	if response != nil && response.StatusCode == http.StatusUpgradeRequired {
		return nil, ErrRefused
	}
	if response != nil && response.StatusCode == http.StatusPreconditionFailed {
		return nil, ErrNoLimits
	}
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", agent.link.Server, err)
	}
	return socket, nil
}

func versionHeader(image string) http.Header {
	header := http.Header{}
	header.Set(ProtocolHeader, strconv.Itoa(Protocol))
	header.Set(ImageHeader, image)
	limits := ReadLimits()
	header.Set(CPUsHeader, strconv.FormatFloat(limits.CPUs, 'f', -1, 64))
	header.Set(MemoryHeader, strconv.Itoa(limits.MemoryMB))
	return header
}

func socketAddress(server string, path string) (string, error) {
	parsed, err := serverURL(server, path)
	if err != nil {
		return "", err
	}
	switch parsed.Scheme {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	}
	return parsed.String(), nil
}

func serverURL(server string, path string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimRight(server, "/"))
	if err != nil || parsed.Host == "" {
		return nil, fmt.Errorf("read server address %q", server)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return nil, fmt.Errorf("server address %q must start with http or https", server)
	}
	parsed.Path = path
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed, nil
}
