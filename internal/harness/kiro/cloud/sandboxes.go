package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
)

const (
	methodStartSSH      = "_kiro/environment/start_ssh_session"
	methodDeleteSession = "session/delete"
	outcomeReady        = "ready"
	outcomeNotReady     = "environmentNotReady"
	outcomeNotFound     = "notFound"
	defaultWakeCheck    = 2 * time.Second
	defaultDoubtAfter   = 15 * time.Second
)

var (
	ErrSandboxGone = errors.New("the kiro sandbox no longer exists")
	errStillWaking = errors.New("the sandbox is still waking")
	errNotCloud    = errors.New("kiro started a local session instead of a cloud one")
)

type Options struct {
	Command     string
	Arguments   []string
	Directory   string
	Logs        io.Writer
	WakeCheck   time.Duration
	DoubtAfter  time.Duration
	BeforeStart func(ctx context.Context)
	Queue       *sync.Mutex
}

type Sandboxes struct {
	options Options
	asking  *sync.Mutex
}

type sshAnswer struct {
	Outcome    string `json:"outcome"`
	Message    string `json:"message"`
	StreamURL  string `json:"streamUrl"`
	TokenValue string `json:"tokenValue"`
}

type createdSession struct {
	SessionID string `json:"sessionId"`
	Meta      struct {
		ExecutionTarget struct {
			Kind string `json:"kind"`
		} `json:"executionTarget"`
	} `json:"_meta"`
}

type silentHandler struct{}

func (silentHandler) HandleNotification(string, json.RawMessage) {}

func (silentHandler) HandleRequest(_ context.Context, method string, _ json.RawMessage) (any, error) {
	return nil, fmt.Errorf("unsupported request %s", method)
}

func DockerCommand() []string {
	return []string{"/usr/bin/docker", "--host", "unix:///var/run/docker.sock"}
}

func NewSandboxes(options Options) *Sandboxes {
	if options.Command == "" {
		options.Command = "kiro-cli"
	}
	if options.Arguments == nil {
		options.Arguments = []string{"acp", "--agent-engine", "v3"}
	}
	if options.Logs == nil {
		options.Logs = io.Discard
	}
	if options.WakeCheck == 0 {
		options.WakeCheck = defaultWakeCheck
	}
	if options.DoubtAfter == 0 {
		options.DoubtAfter = defaultDoubtAfter
	}
	if options.Queue == nil {
		options.Queue = &sync.Mutex{}
	}
	return &Sandboxes{options: options, asking: options.Queue}
}

func (sandboxes *Sandboxes) Create(ctx context.Context, environment []string) (string, error) {
	var created createdSession
	err := sandboxes.ask(ctx, environment, func(connection *acp.Connection) error {
		params := acp.NewSessionParams{
			Cwd: sandboxes.options.Directory, MCPServers: []acp.MCPServer{},
			Meta: map[string]any{"kiro": map[string]any{"executionTarget": map[string]string{"kind": "cloud-sandbox"}}},
		}
		return connection.Call(ctx, acp.MethodSessionNew, params, &created)
	})
	if err != nil {
		return "", fmt.Errorf("create kiro sandbox: %w", err)
	}
	if created.Meta.ExecutionTarget.Kind != "cloud-sandbox" {
		return "", errNotCloud
	}
	return created.SessionID, nil
}

func (sandboxes *Sandboxes) Delete(ctx context.Context, environment []string, sessionID string) error {
	err := sandboxes.ask(ctx, environment, func(connection *acp.Connection) error {
		return connection.Call(ctx, methodDeleteSession, map[string]string{"sessionId": sessionID}, nil)
	})
	if err != nil {
		return fmt.Errorf("delete kiro sandbox: %w", err)
	}
	return nil
}

func (sandboxes *Sandboxes) Dial(ctx context.Context, environment []string, sessionID string) (net.Conn, error) {
	access, err := sandboxes.access(ctx, environment, sessionID, sandboxes.options.DoubtAfter)
	if errors.Is(err, errStillWaking) {
		access, err = sandboxes.accessUnlessGone(ctx, environment, sessionID)
	}
	if err != nil {
		return nil, fmt.Errorf("reach kiro sandbox: %w", err)
	}
	return OpenTunnel(ctx, access)
}

func (sandboxes *Sandboxes) accessUnlessGone(ctx context.Context, environment []string, sessionID string) (Access, error) {
	if exists, err := sandboxes.exists(ctx, environment, sessionID); err == nil && !exists {
		return Access{}, ErrSandboxGone
	}
	return sandboxes.access(ctx, environment, sessionID, 0)
}

func (sandboxes *Sandboxes) access(ctx context.Context, environment []string, sessionID string, limit time.Duration) (Access, error) {
	var access Access
	err := sandboxes.ask(ctx, environment, func(connection *acp.Connection) error {
		granted, err := sandboxes.waitForAccess(ctx, connection, sessionID, limit)
		access = granted
		return err
	})
	return access, err
}

func (sandboxes *Sandboxes) waitForAccess(ctx context.Context, connection *acp.Connection, sessionID string, limit time.Duration) (Access, error) {
	startedAt := time.Now()
	for {
		var answer sshAnswer
		if err := connection.Call(ctx, methodStartSSH, map[string]string{"sessionId": sessionID}, &answer); err != nil {
			return Access{}, err
		}
		switch answer.Outcome {
		case outcomeReady:
			return Access{StreamURL: answer.StreamURL, Token: answer.TokenValue}, nil
		case outcomeNotFound:
			return Access{}, ErrSandboxGone
		case outcomeNotReady:
			if limit > 0 && time.Since(startedAt) >= limit {
				return Access{}, errStillWaking
			}
		default:
			return Access{}, fmt.Errorf("kiro answered %q: %s", answer.Outcome, answer.Message)
		}
		select {
		case <-ctx.Done():
			return Access{}, fmt.Errorf("wait for the sandbox to wake: %w", ctx.Err())
		case <-time.After(sandboxes.options.WakeCheck):
		}
	}
}

func (sandboxes *Sandboxes) ask(ctx context.Context, environment []string, question func(connection *acp.Connection) error) error {
	sandboxes.asking.Lock()
	defer sandboxes.asking.Unlock()
	if sandboxes.options.BeforeStart != nil {
		sandboxes.options.BeforeStart(ctx)
	}
	process, err := acp.StartProcess(sandboxes.options.Command, sandboxes.options.Arguments, sandboxes.options.Directory, environment, silentHandler{}, sandboxes.options.Logs)
	if err != nil {
		return fmt.Errorf("start kiro: %w", err)
	}
	defer process.Stop(context.WithoutCancel(ctx))
	params := acp.InitializeParams{ProtocolVersion: acp.ProtocolVersion, ClientInfo: acp.ClientInfo{Name: "miko", Version: "0.1.0"}}
	if err := process.Connection.Call(ctx, acp.MethodInitialize, params, nil); err != nil {
		return fmt.Errorf("initialize kiro: %w", err)
	}
	return question(process.Connection)
}
