package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	cancelWait       = 10 * time.Second
	sessionFileName  = "agent-session-id"
	stopReasonCancel = "cancelled"
)

type session struct {
	antigravity *Antigravity
	id          string
	mutex       sync.Mutex
	setup       harness.Setup
	selection   harness.Selection
	agentID     string
	loadedOn    *acp.Process
	applied     map[string]string
	running     bool
	tokens      int
	steers      []chan struct{}
	closing     bool
	steered     hostcli.SteerSignal
	translate   *translator
}

func newSession(antigravity *Antigravity, id string, setup harness.Setup) *session {
	return &session{antigravity: antigravity, id: id, setup: setup, applied: map[string]string{}, translate: newTranslator(id)}
}

func (current *session) updateSetup(setup harness.Setup) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.setup = setup
}

func (current *session) configure(selection harness.Selection) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.selection = selection
}

func (current *session) answering() bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.running
}

func (current *session) folder() string {
	current.mutex.Lock()
	owner := current.setup.Owner
	current.mutex.Unlock()
	if owner == "" {
		owner = "chats"
	}
	return filepath.Join(current.antigravity.options.Home, "bots", hostcli.SafeName(owner))
}

func (current *session) sessionFile() string {
	return filepath.Join(current.antigravity.options.Home, "sessions", hostcli.SafeName(current.id), sessionFileName)
}

func (current *session) prompt(ctx context.Context, blocks []acp.ContentBlock) (harness.StopReason, error) {
	process, err := current.antigravity.connection(ctx)
	if err != nil {
		return "", err
	}
	if err := current.reserve(); err != nil {
		return "", err
	}
	defer current.finish()
	if err := current.ensureSession(ctx, process); err != nil {
		return "", err
	}
	if err := current.applySelection(ctx, process); err != nil {
		return "", err
	}
	reason, err := current.send(ctx, process, blocks)
	current.waitForSteers()
	return reason, err
}

func (current *session) send(ctx context.Context, process *acp.Process, blocks []acp.ContentBlock) (harness.StopReason, error) {
	answered := make(chan error, 1)
	var result acp.PromptResult
	go func() {
		answered <- process.Connection.Call(context.Background(), acp.MethodSessionPrompt, acp.PromptParams{SessionID: current.agentSession(), Prompt: blocks}, &result)
	}()
	select {
	case err := <-answered:
		if err != nil {
			return "", fmt.Errorf("antigravity prompt: %w", err)
		}
		current.addTokens(result.Usage)
		if result.StopReason == stopReasonCancel {
			return harness.StopCancelled, nil
		}
		return harness.StopEndTurn, nil
	case <-ctx.Done():
		current.cancel()
		select {
		case <-answered:
		case <-time.After(cancelWait):
		}
		return harness.StopCancelled, nil
	}
}

func (current *session) waitForSteers() {
	for {
		current.mutex.Lock()
		pending := current.steers
		current.steers = nil
		if len(pending) == 0 {
			current.closing = true
		}
		current.mutex.Unlock()
		if len(pending) == 0 {
			return
		}
		for _, done := range pending {
			<-done
		}
	}
}

func (current *session) reserve() error {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.running {
		return fmt.Errorf("antigravity session %s is already answering", current.id)
	}
	current.running = true
	current.closing = false
	current.tokens = 0
	return nil
}

func (current *session) finish() {
	current.mutex.Lock()
	tokens := current.tokens
	current.running = false
	current.tokens = 0
	events := current.translate.unfinishedTools()
	current.mutex.Unlock()
	current.steered.Reset()
	current.antigravity.touch()
	for _, event := range events {
		current.antigravity.emit(event)
	}
	if tokens > 0 {
		current.antigravity.emit(harness.Event{HarnessSessionID: current.id, Kind: harness.EventTurnCost, Cost: float64(tokens)})
	}
}

func (current *session) addTokens(usage *acp.TokenUsage) {
	if usage == nil {
		return
	}
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.tokens += usage.TotalTokens
}

func (current *session) ensureSession(ctx context.Context, process *acp.Process) error {
	current.mutex.Lock()
	loaded := current.loadedOn == process
	if current.agentID == "" {
		current.agentID = current.savedSession()
	}
	agentID := current.agentID
	current.mutex.Unlock()
	if loaded {
		return nil
	}
	if agentID == "" {
		return current.newAgentSession(ctx, process)
	}
	err := current.resumeAgentSession(ctx, process, agentID)
	if err == nil {
		return nil
	}
	log.Printf("antigravity: start a new session for %s: %v", current.id, err)
	return current.newAgentSession(ctx, process)
}

func (current *session) newAgentSession(ctx context.Context, process *acp.Process) error {
	folder := current.folder()
	if err := hostcli.EnsureFolder(folder); err != nil {
		return err
	}
	servers, meta := current.toolServers()
	params := acp.NewSessionParams{Cwd: folder, MCPServers: mcpServers(servers), Meta: meta}
	var result acp.NewSessionResult
	if err := process.Connection.Call(ctx, acp.MethodSessionNew, params, &result); err != nil {
		return fmt.Errorf("antigravity new session: %w", err)
	}
	current.antigravity.rememberTier(tierOf(result.Meta))
	current.bind(process, result.SessionID, result.ConfigOptions, servers)
	return current.saveSession(result.SessionID)
}

func (current *session) resumeAgentSession(ctx context.Context, process *acp.Process, agentID string) error {
	servers, meta := current.toolServers()
	params := acp.ResumeSessionParams{SessionID: agentID, Cwd: current.folder(), MCPServers: mcpServers(servers), Meta: meta}
	var result acp.ResumeSessionResult
	if err := process.Connection.Call(ctx, acp.MethodSessionResume, params, &result); err != nil {
		return fmt.Errorf("antigravity resume session: %w", err)
	}
	current.bind(process, agentID, result.ConfigOptions, servers)
	return nil
}

func (current *session) toolServers() ([]harness.ToolServer, map[string]any) {
	current.mutex.Lock()
	setup := current.setup
	current.mutex.Unlock()
	servers := append([]harness.ToolServer{}, setup.ToolServers...)
	if current.antigravity.options.ToolServer != nil {
		servers = append(servers, current.antigravity.options.ToolServer(machinetools.Session{ID: current.id, Cwd: setup.Cwd, Steered: current.steered.Next}))
	}
	return servers, sessionMeta(servers, setup.Cwd)
}

func (current *session) bind(process *acp.Process, agentID string, options []acp.ConfigOption, servers []harness.ToolServer) {
	current.mutex.Lock()
	current.agentID = agentID
	current.loadedOn = process
	current.applied = currentValues(options)
	current.translate.serverNames = serverNamesOf(servers)
	current.mutex.Unlock()
	current.antigravity.bindAgentSession(agentID, current)
}

func currentValues(options []acp.ConfigOption) map[string]string {
	values := map[string]string{}
	for _, option := range options {
		var value string
		if json.Unmarshal(option.CurrentValue, &value) == nil {
			values[option.ID] = value
		}
	}
	return values
}

func (current *session) applySelection(ctx context.Context, process *acp.Process) error {
	current.mutex.Lock()
	wanted := map[string]string{modelConfigID: current.selection.Model, effortConfigID: current.selection.Options[effortConfigID]}
	applied := current.applied
	agentID := current.agentID
	current.mutex.Unlock()
	for _, configID := range []string{modelConfigID, effortConfigID} {
		value := wanted[configID]
		if value == "" || applied[configID] == value {
			continue
		}
		params := acp.SetConfigOptionParams{SessionID: agentID, ConfigID: configID, Value: value}
		if err := process.Connection.Call(ctx, acp.MethodSetConfigOption, params, nil); err != nil {
			return fmt.Errorf("antigravity set %s: %w", configID, err)
		}
		current.mutex.Lock()
		current.applied[configID] = value
		current.mutex.Unlock()
	}
	return nil
}

func (current *session) savedSession() string {
	data, err := os.ReadFile(current.sessionFile())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (current *session) saveSession(agentID string) error {
	path := current.sessionFile()
	if err := hostcli.EnsureFolder(filepath.Dir(path)); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(agentID), 0o600); err != nil {
		return fmt.Errorf("save antigravity session: %w", err)
	}
	return nil
}

func (current *session) agentSession() string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.agentID
}

func (current *session) steer(text string) error {
	current.mutex.Lock()
	process, agentID := current.loadedOn, current.agentID
	open := current.running && !current.closing && process != nil && agentID != ""
	done := make(chan struct{})
	if open {
		current.steers = append(current.steers, done)
	}
	current.mutex.Unlock()
	if !open {
		return fmt.Errorf("antigravity session %s is not answering", current.id)
	}
	go func() {
		defer close(done)
		var result acp.PromptResult
		params := acp.PromptParams{SessionID: agentID, Prompt: []acp.ContentBlock{{Type: "text", Text: text}}}
		if err := process.Connection.Call(context.Background(), acp.MethodSessionPrompt, params, &result); err != nil {
			log.Printf("antigravity: steer %s: %v", current.id, err)
			return
		}
		current.addTokens(result.Usage)
	}()
	current.steered.Fire()
	return nil
}

func (current *session) cancel() error {
	current.mutex.Lock()
	running, process, agentID := current.running, current.loadedOn, current.agentID
	current.mutex.Unlock()
	if !running || process == nil || agentID == "" {
		return nil
	}
	return process.Connection.Notify(acp.MethodSessionCancel, acp.CancelParams{SessionID: agentID})
}

func tierOf(meta json.RawMessage) string {
	var fields struct {
		Antigravity struct {
			Tier struct {
				Name string `json:"name"`
			} `json:"tier"`
		} `json:"antigravity"`
	}
	if json.Unmarshal(meta, &fields) != nil {
		return ""
	}
	return fields.Antigravity.Tier.Name
}
