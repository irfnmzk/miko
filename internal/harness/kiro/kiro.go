package kiro

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

type Options struct {
	Command          string
	Arguments        []string
	Directory        string
	Environment      []string
	Logs             io.Writer
	Listener         harness.Listener
	Machines         harness.MachineFinder
	Shells           harness.ShellFinder
	Background       harness.Backgrounder
	Foreground       time.Duration
	ToolServerVisits func(server harness.ToolServer) int
	ToolsWait        time.Duration
	BeforeStart      func(ctx context.Context)
}

type Kiro struct {
	options      Options
	starting     sync.Mutex
	process      *acp.Process
	state        sync.Mutex
	resumed      map[string]bool
	toolServers  map[string]bool
	replaying    map[string]bool
	configs      map[string]*sessionConfig
	setups       map[string]harness.Setup
	steers       map[string]map[string]string
	shells       map[string]string
	catalogMutex sync.Mutex
	catalog      *harness.Catalog
	catalogAt    time.Time
	terminals    *terminals
	marks        *steeringMarks
	activity     activity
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
	return &Kiro{
		options:     options,
		resumed:     map[string]bool{},
		toolServers: map[string]bool{},
		shells:      map[string]string{},
		replaying:   map[string]bool{},
		configs:     map[string]*sessionConfig{},
		setups:      map[string]harness.Setup{},
		steers:      map[string]map[string]string{},
		terminals:   newTerminals(),
		marks:       newSteeringMarks(),
	}
}

func (kiro *Kiro) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return "", err
	}
	var result acp.NewSessionResult
	shell := kiro.shellFor(ctx, setup.Cwd)
	params := acp.NewSessionParams{Cwd: setup.Cwd, MCPServers: mcpServers(setup.ToolServers), Meta: shellMeta(shell)}
	if err := connection.Call(ctx, acp.MethodSessionNew, params, &result); err != nil {
		return "", fmt.Errorf("kiro new session: %w", err)
	}
	kiro.rememberSetup(result.SessionID, setup)
	kiro.rememberShell(result.SessionID, shell)
	kiro.configFor(result.SessionID).replace(result.ConfigOptions)
	kiro.rememberToolServers(setup.ToolServers)
	kiro.markResumed(result.SessionID)
	return result.SessionID, nil
}

func (kiro *Kiro) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	kiro.rememberSetup(harnessSessionID, setup)
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	if kiro.isResumed(harnessSessionID) {
		return nil
	}
	kiro.setReplaying(harnessSessionID, true)
	defer kiro.setReplaying(harnessSessionID, false)
	shell := kiro.shellFor(ctx, setup.Cwd)
	params := acp.LoadSessionParams{SessionID: harnessSessionID, Cwd: setup.Cwd, MCPServers: mcpServers(setup.ToolServers), Meta: shellMeta(shell)}
	var result acp.LoadSessionResult
	visitsBefore := kiro.visitsOf(setup.ToolServers)
	if err := connection.Call(ctx, acp.MethodSessionLoad, params, &result); err != nil {
		return fmt.Errorf("kiro load session %s: %w", harnessSessionID, err)
	}
	if err := kiro.confirmToolServers(ctx, setup.ToolServers, visitsBefore); err != nil {
		return fmt.Errorf("kiro load session %s: %w", harnessSessionID, err)
	}
	kiro.rememberShell(harnessSessionID, shell)
	kiro.configFor(harnessSessionID).replace(result.ConfigOptions)
	kiro.markResumed(harnessSessionID)
	return nil
}

func (kiro *Kiro) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	kiro.activity.begin()
	defer kiro.activity.end()
	defer kiro.forgetSetup(harnessSessionID)
	stopReason, err := kiro.prompt(ctx, harnessSessionID, prompt)
	if errors.Is(err, acp.ErrConnectionClosed) {
		if resumeErr := kiro.resumeAfterConnectionClosed(ctx, harnessSessionID); resumeErr != nil {
			err = resumeErr
		}
	}
	kiro.releaseHeldText(harnessSessionID)
	if err != nil {
		return "", promptError(err)
	}
	return stopReason, nil
}

func (kiro *Kiro) prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return "", err
	}
	blocks := []acp.ContentBlock{{Type: "text", Text: prompt.Text}}
	for _, image := range prompt.Images {
		blocks = append(blocks, acp.ContentBlock{Type: "image", MimeType: image.MimeType, Data: base64.StdEncoding.EncodeToString(image.Data)})
	}
	params := acp.PromptParams{SessionID: harnessSessionID, Prompt: blocks}
	var result acp.PromptResult
	if err := connection.Call(ctx, acp.MethodSessionPrompt, params, &result); err != nil {
		return "", err
	}
	return harness.StopReason(result.StopReason), nil
}

func (kiro *Kiro) resumeAfterConnectionClosed(ctx context.Context, harnessSessionID string) error {
	setup, found := kiro.sessionSetup(harnessSessionID)
	if !found {
		return acp.ErrConnectionClosed
	}
	return kiro.ResumeSession(ctx, harnessSessionID, setup)
}

func (kiro *Kiro) releaseHeldText(harnessSessionID string) {
	if held := kiro.marks.release(harnessSessionID); held != "" {
		kiro.options.Listener(harness.Event{HarnessSessionID: harnessSessionID, Kind: harness.EventTextDelta, Text: held})
	}
}

func (kiro *Kiro) Cancel(harnessSessionID string) error {
	kiro.terminals.killSession(harnessSessionID)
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
	kiro.stopProcess(ctx)
	return nil
}

func (kiro *Kiro) stopProcess(ctx context.Context) {
	kiro.terminals.killAll()
	if kiro.process != nil {
		kiro.process.Stop(ctx)
		kiro.process = nil
	}
}

func (kiro *Kiro) HandleNotification(method string, params json.RawMessage) {
	if kiro.handleContextSignal(method, params) {
		return
	}
	if method != acp.MethodSessionUpdate || kiro.options.Listener == nil {
		return
	}
	var notification acp.SessionNotification
	if err := json.Unmarshal(params, &notification); err != nil {
		return
	}
	if options, isConfig := configOptionsOf(notification.Update); isConfig {
		kiro.configFor(notification.SessionID).replace(options)
		return
	}
	if kiro.isReplaying(notification.SessionID) {
		return
	}
	if event, known := sessionInfoEvent(notification.SessionID, notification.Update); known {
		kiro.options.Listener(event)
		return
	}
	event, known := translateUpdate(notification.SessionID, notification.Update)
	if !known {
		return
	}
	if event.Kind == harness.EventTextDelta {
		event.Text = kiro.marks.clean(notification.SessionID, event.Text)
		if event.Text == "" {
			return
		}
	}
	kiro.options.Listener(event)
}

func (kiro *Kiro) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if method != acp.MethodRequestPermission && kiro.options.Machines != nil {
		return kiro.handleMachineRequest(ctx, method, params)
	}
	if method != acp.MethodRequestPermission {
		return nil, fmt.Errorf("unsupported request %s", method)
	}
	var request acp.RequestPermissionParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode permission request: %w", err)
	}
	return allow(request.Options), nil
}

func allow(options []acp.PermissionOption) acp.RequestPermissionResult {
	for _, kind := range []string{"allow_always", "allow_once"} {
		for _, option := range options {
			if option.Kind == kind {
				return acp.RequestPermissionResult{Outcome: acp.PermissionOutcome{Outcome: "selected", OptionID: option.OptionID}}
			}
		}
	}
	return acp.RequestPermissionResult{Outcome: acp.PermissionOutcome{Outcome: "cancelled"}}
}

func (kiro *Kiro) connection(ctx context.Context) (*acp.Connection, error) {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	kiro.activity.touch()
	if kiro.process != nil && !hasExited(kiro.process) {
		select {
		case <-kiro.process.Connection.Done():
			kiro.stopProcess(ctx)
		default:
			return kiro.process.Connection, nil
		}
	}
	if kiro.process != nil {
		kiro.stopProcess(ctx)
	}
	kiro.forgetResumedSessions()
	if kiro.options.BeforeStart != nil {
		kiro.options.BeforeStart(ctx)
	}
	command, _ := kiro.command()
	process, err := acp.StartProcess(command, kiro.options.Arguments, kiro.options.Directory, kiro.options.Environment, kiro, kiro.options.Logs)
	if err != nil {
		return nil, fmt.Errorf("start kiro: %w", err)
	}
	if err := initialize(ctx, process.Connection, kiro.options.Machines != nil); err != nil {
		process.Stop(ctx)
		return nil, err
	}
	kiro.process = process
	return process.Connection, nil
}

func initialize(ctx context.Context, connection *acp.Connection, servesMachine bool) error {
	params := acp.InitializeParams{
		ProtocolVersion: acp.ProtocolVersion,
		ClientInfo:      acp.ClientInfo{Name: "miko", Version: "0.1.0"},
	}
	if servesMachine {
		params.ClientCapabilities = acp.ClientCapabilities{
			FileSystem: acp.FileSystemCapabilities{ReadTextFile: true, WriteTextFile: true},
			Terminal:   true,
		}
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
	kiro.toolServers = map[string]bool{}
	kiro.configs = map[string]*sessionConfig{}
}

func (kiro *Kiro) rememberSetup(harnessSessionID string, setup harness.Setup) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	kiro.setups[harnessSessionID] = setup
}

func (kiro *Kiro) sessionSetup(harnessSessionID string) (harness.Setup, bool) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	setup, found := kiro.setups[harnessSessionID]
	return setup, found
}

func (kiro *Kiro) forgetSetup(harnessSessionID string) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	delete(kiro.setups, harnessSessionID)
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

func configOptionsOf(raw json.RawMessage) ([]acp.ConfigOption, bool) {
	var update struct {
		Kind          string             `json:"sessionUpdate"`
		ConfigOptions []acp.ConfigOption `json:"configOptions"`
	}
	if json.Unmarshal(raw, &update) != nil || update.Kind != acp.UpdateConfigOption {
		return nil, false
	}
	return update.ConfigOptions, true
}

func mcpServers(servers []harness.ToolServer) []acp.MCPServer {
	converted := make([]acp.MCPServer, 0, len(servers))
	for _, server := range servers {
		headers := make([]acp.HTTPHeader, 0, len(server.Headers))
		for _, header := range server.Headers {
			headers = append(headers, acp.HTTPHeader{Name: header.Name, Value: header.Value})
		}
		converted = append(converted, acp.MCPServer{Type: "http", Name: server.Name, URL: server.URL, Headers: headers})
	}
	return converted
}
