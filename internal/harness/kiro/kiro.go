package kiro

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

type Options struct {
	Command   string
	Arguments []string
	Directory string
	Logs      io.Writer
	Listener  harness.Listener
}

type Kiro struct {
	options   Options
	starting  sync.Mutex
	process   *acp.Process
	state     sync.Mutex
	resumed   map[string]bool
	replaying map[string]bool
}

func New(options Options) *Kiro {
	if options.Command == "" {
		options.Command = "kiro-cli"
	}
	if options.Arguments == nil {
		options.Arguments = []string{"acp", "--agent-engine", "v3"}
	}
	if options.Logs == nil {
		options.Logs = io.Discard
	}
	return &Kiro{options: options, resumed: map[string]bool{}, replaying: map[string]bool{}}
}

func (kiro *Kiro) NewSession(ctx context.Context, cwd string) (string, error) {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return "", err
	}
	var result acp.NewSessionResult
	if err := connection.Call(ctx, acp.MethodSessionNew, acp.NewSessionParams{Cwd: cwd, MCPServers: []any{}}, &result); err != nil {
		return "", fmt.Errorf("kiro new session: %w", err)
	}
	kiro.markResumed(result.SessionID)
	return result.SessionID, nil
}

func (kiro *Kiro) ResumeSession(ctx context.Context, harnessSessionID string, cwd string) error {
	if kiro.isResumed(harnessSessionID) {
		return nil
	}
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	kiro.setReplaying(harnessSessionID, true)
	defer kiro.setReplaying(harnessSessionID, false)
	params := acp.LoadSessionParams{SessionID: harnessSessionID, Cwd: cwd, MCPServers: []any{}}
	if err := connection.Call(ctx, acp.MethodSessionLoad, params, nil); err != nil {
		return fmt.Errorf("kiro load session %s: %w", harnessSessionID, err)
	}
	kiro.markResumed(harnessSessionID)
	return nil
}

func (kiro *Kiro) Prompt(ctx context.Context, harnessSessionID string, text string) error {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	params := acp.PromptParams{SessionID: harnessSessionID, Prompt: []acp.ContentBlock{{Type: "text", Text: text}}}
	var result acp.PromptResult
	if err := connection.Call(ctx, acp.MethodSessionPrompt, params, &result); err != nil {
		return fmt.Errorf("kiro prompt: %w", err)
	}
	return nil
}

func (kiro *Kiro) Cancel(harnessSessionID string) error {
	kiro.starting.Lock()
	process := kiro.process
	kiro.starting.Unlock()
	if process == nil {
		return nil
	}
	return process.Connection.Notify(acp.MethodSessionCancel, acp.CancelParams{SessionID: harnessSessionID})
}

func (kiro *Kiro) Close(ctx context.Context) error {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	if kiro.process != nil {
		kiro.process.Stop(ctx)
		kiro.process = nil
	}
	return nil
}

func (kiro *Kiro) HandleNotification(method string, params json.RawMessage) {
	if method != acp.MethodSessionUpdate || kiro.options.Listener == nil {
		return
	}
	var notification acp.SessionNotification
	if err := json.Unmarshal(params, &notification); err != nil {
		return
	}
	if kiro.isReplaying(notification.SessionID) {
		return
	}
	var update acp.SessionUpdate
	if err := json.Unmarshal(notification.Update, &update); err != nil {
		return
	}
	if update.Kind == acp.UpdateAgentMessageChunk && update.Content.Type == "text" {
		kiro.options.Listener(harness.Event{HarnessSessionID: notification.SessionID, Kind: harness.EventTextDelta, Text: update.Content.Text})
	}
}

func (kiro *Kiro) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if method != acp.MethodRequestPermission {
		return nil, fmt.Errorf("unsupported request %s", method)
	}
	var request acp.RequestPermissionParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode permission request: %w", err)
	}
	return rejectOnce(request.Options), nil
}

func rejectOnce(options []acp.PermissionOption) acp.RequestPermissionResult {
	for _, option := range options {
		if option.Kind == "reject_once" {
			return acp.RequestPermissionResult{Outcome: acp.PermissionOutcome{Outcome: "selected", OptionID: option.OptionID}}
		}
	}
	return acp.RequestPermissionResult{Outcome: acp.PermissionOutcome{Outcome: "cancelled"}}
}

func (kiro *Kiro) connection(ctx context.Context) (*acp.Connection, error) {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	if kiro.process != nil && !hasExited(kiro.process) {
		return kiro.process.Connection, nil
	}
	kiro.forgetResumedSessions()
	process, err := acp.StartProcess(kiro.options.Command, kiro.options.Arguments, kiro.options.Directory, kiro, kiro.options.Logs)
	if err != nil {
		return nil, fmt.Errorf("start kiro: %w", err)
	}
	if err := initialize(ctx, process.Connection); err != nil {
		process.Stop(ctx)
		return nil, err
	}
	kiro.process = process
	return process.Connection, nil
}

func initialize(ctx context.Context, connection *acp.Connection) error {
	params := acp.InitializeParams{
		ProtocolVersion: acp.ProtocolVersion,
		ClientInfo:      acp.ClientInfo{Name: "miko", Version: "0.1.0"},
	}
	var result acp.InitializeResult
	if err := connection.Call(ctx, acp.MethodInitialize, params, &result); err != nil {
		return fmt.Errorf("initialize kiro: %w", err)
	}
	if !result.AgentCapabilities.LoadSession {
		return errors.New("kiro cannot load sessions")
	}
	return nil
}

func hasExited(process *acp.Process) bool {
	select {
	case <-process.Exited():
		return true
	default:
		return false
	}
}

func (kiro *Kiro) markResumed(harnessSessionID string) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	kiro.resumed[harnessSessionID] = true
}

func (kiro *Kiro) isResumed(harnessSessionID string) bool {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	return kiro.resumed[harnessSessionID]
}

func (kiro *Kiro) forgetResumedSessions() {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	kiro.resumed = map[string]bool{}
}

func (kiro *Kiro) setReplaying(harnessSessionID string, replaying bool) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	if replaying {
		kiro.replaying[harnessSessionID] = true
		return
	}
	delete(kiro.replaying, harnessSessionID)
}

func (kiro *Kiro) isReplaying(harnessSessionID string) bool {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	return kiro.replaying[harnessSessionID]
}
