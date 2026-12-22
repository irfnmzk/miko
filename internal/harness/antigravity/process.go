package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
)

func (antigravity *Antigravity) geminiDir() string {
	return filepath.Join(antigravity.options.Home, geminiFolder)
}

func (antigravity *Antigravity) connection(ctx context.Context) (*acp.Process, error) {
	antigravity.starting.Lock()
	defer antigravity.starting.Unlock()
	antigravity.touch()
	antigravity.mutex.Lock()
	running := antigravity.process
	antigravity.mutex.Unlock()
	if running != nil && !hasExited(running) {
		return running, nil
	}
	process, err := antigravity.startProcess(ctx)
	if err != nil {
		return nil, err
	}
	antigravity.mutex.Lock()
	antigravity.process = process
	antigravity.byAgent = map[string]*session{}
	antigravity.mutex.Unlock()
	return process, nil
}

func (antigravity *Antigravity) startProcess(ctx context.Context) (*acp.Process, error) {
	command, found := antigravity.command()
	if !found {
		return nil, fmt.Errorf("antigravity is not installed; install it with %s", installCommandFor())
	}
	if err := writeAgentFile(antigravity.geminiDir()); err != nil {
		return nil, err
	}
	run := exec.Command(command, processArguments(antigravity.geminiDir())...)
	run.Dir = antigravity.options.Home
	run.Env = antigravity.environment()
	console.HideWindow(run)
	process, err := acp.StartCommand(run, antigravity, antigravity.options.Logs)
	if err != nil {
		return nil, fmt.Errorf("start antigravity: %w", err)
	}
	if err := initialize(ctx, process.Connection); err != nil {
		process.Stop(ctx)
		return nil, err
	}
	return process, nil
}

func initialize(ctx context.Context, connection *acp.Connection) error {
	initCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	params := acp.InitializeParams{ProtocolVersion: acp.ProtocolVersion, ClientInfo: acp.ClientInfo{Name: "miko", Version: "0.1.0"}}
	var result acp.InitializeResult
	if err := connection.Call(initCtx, acp.MethodInitialize, params, &result); err != nil {
		return fmt.Errorf("initialize antigravity: %w", err)
	}
	return nil
}

func (antigravity *Antigravity) stopProcess(ctx context.Context) {
	antigravity.starting.Lock()
	defer antigravity.starting.Unlock()
	antigravity.mutex.Lock()
	process := antigravity.process
	antigravity.process = nil
	antigravity.byAgent = map[string]*session{}
	antigravity.mutex.Unlock()
	if process != nil {
		process.Stop(ctx)
	}
}

func hasExited(process *acp.Process) bool {
	select {
	case <-process.Exited():
		return true
	default:
		return false
	}
}

func (antigravity *Antigravity) HandleNotification(method string, params json.RawMessage) {
	if method != acp.MethodSessionUpdate {
		return
	}
	var notification acp.SessionNotification
	if json.Unmarshal(params, &notification) != nil {
		return
	}
	current := antigravity.sessionOfAgent(notification.SessionID)
	if current == nil {
		return
	}
	for _, event := range current.handleUpdate(notification.Update) {
		antigravity.emit(event)
	}
}

func (antigravity *Antigravity) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	if method != acp.MethodRequestPermission {
		return nil, fmt.Errorf("miko does not answer antigravity's %s", method)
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

func (antigravity *Antigravity) command() (string, bool) {
	home, _ := os.UserHomeDir()
	return hostcli.Find(antigravity.options.Command, home, runtime.GOOS)
}

func (antigravity *Antigravity) environment() []string {
	return cliEnvironment(os.Environ(), antigravity.geminiDir(), antigravity.options.Environment)
}
