package kiro

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	methodShellType   = "_kiro/terminal/shell_type"
	shellApprovalWait = 100 * time.Second
)

type terminal struct {
	sessionID string
	line      string
	process   harness.MachineProcess
	limit     int
	moving    sync.Mutex
	moved     chan struct{}
	movedNote string
}

type terminals struct {
	mutex  sync.Mutex
	nextID int
	byID   map[string]*terminal
}

func newTerminals() *terminals {
	return &terminals{byID: map[string]*terminal{}}
}

func (registry *terminals) add(created *terminal) string {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	registry.nextID++
	id := "terminal-" + strconv.Itoa(registry.nextID)
	registry.byID[id] = created
	return id
}

func (registry *terminals) find(id string) (*terminal, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	found, exists := registry.byID[id]
	if !exists {
		return nil, fmt.Errorf("unknown terminal %s", id)
	}
	return found, nil
}

func (registry *terminals) remove(id string) *terminal {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	found := registry.byID[id]
	delete(registry.byID, id)
	return found
}

func (registry *terminals) killAll() {
	registry.mutex.Lock()
	all := registry.byID
	registry.byID = map[string]*terminal{}
	registry.mutex.Unlock()
	for _, each := range all {
		each.killUnlessMoved()
	}
}

func (registry *terminals) killSession(sessionID string) {
	for _, each := range registry.ofSession(sessionID) {
		each.killUnlessMoved()
	}
}

func (registry *terminals) ofSession(sessionID string) []*terminal {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	var found []*terminal
	for _, each := range registry.byID {
		if each.sessionID == sessionID {
			found = append(found, each)
		}
	}
	return found
}

func (running *terminal) killUnlessMoved() {
	if !running.isMoved() {
		running.process.Kill()
	}
}

func (kiro *Kiro) handleMachineRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	switch method {
	case methodShellType:
		return map[string]string{"shellType": kiro.shellOf(ctx, params)}, nil
	case acp.MethodReadTextFile:
		return kiro.readTextFile(ctx, params)
	case acp.MethodWriteTextFile:
		return kiro.writeTextFile(ctx, params)
	case acp.MethodTerminalCreate:
		return kiro.createTerminal(ctx, params)
	case acp.MethodTerminalOutput:
		return kiro.terminalOutput(params)
	case acp.MethodTerminalWait:
		return kiro.waitForTerminal(ctx, params)
	case acp.MethodTerminalKill:
		return kiro.killTerminal(params)
	case acp.MethodTerminalRelease:
		return kiro.releaseTerminal(params)
	}
	return nil, fmt.Errorf("unsupported request %s", method)
}

func (kiro *Kiro) readTextFile(ctx context.Context, params json.RawMessage) (any, error) {
	var request acp.ReadTextFileParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode read request: %w", err)
	}
	machine, err := kiro.options.Machines(ctx, request.SessionID)
	if err != nil {
		return nil, err
	}
	content, err := machine.ReadFile(ctx, request.Path)
	if err != nil {
		return nil, err
	}
	return acp.ReadTextFileResult{Content: selectLines(string(content), request.Line, request.Limit)}, nil
}

func selectLines(content string, firstLine int, limit int) string {
	if firstLine <= 1 && limit <= 0 {
		return content
	}
	lines := strings.SplitAfter(content, "\n")
	start := max(firstLine-1, 0)
	if start >= len(lines) {
		return ""
	}
	end := len(lines)
	if limit > 0 {
		end = min(start+limit, end)
	}
	return strings.Join(lines[start:end], "")
}

func (kiro *Kiro) writeTextFile(ctx context.Context, params json.RawMessage) (any, error) {
	var request acp.WriteTextFileParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode write request: %w", err)
	}
	machine, err := kiro.options.Machines(ctx, request.SessionID)
	if err != nil {
		return nil, err
	}
	if err := machine.WriteFile(ctx, request.Path, strings.NewReader(request.Content)); err != nil {
		return nil, err
	}
	return nil, nil
}

func (kiro *Kiro) shellOf(ctx context.Context, params json.RawMessage) string {
	var request struct {
		SessionID string `json:"sessionId"`
	}
	json.Unmarshal(params, &request)
	kiro.state.Lock()
	defer kiro.state.Unlock()
	if shell, known := kiro.shells[request.SessionID]; known {
		return shell
	}
	return harness.ShellBash
}

func (kiro *Kiro) shellFor(ctx context.Context, folder string) string {
	if kiro.options.Shells == nil {
		return harness.ShellBash
	}
	return kiro.options.Shells(ctx, folder)
}

func (kiro *Kiro) rememberShell(harnessSessionID string, shell string) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	kiro.shells[harnessSessionID] = shell
}

func shellMeta(shell string) map[string]any {
	return map[string]any{"kiro": map[string]any{"shellType": shell}}
}

func (kiro *Kiro) createTerminal(ctx context.Context, params json.RawMessage) (any, error) {
	var request acp.CreateTerminalParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode terminal request: %w", err)
	}
	machine, err := kiro.options.Machines(ctx, request.SessionID)
	if err != nil {
		return nil, err
	}
	process, err := machine.Start(ctx, harness.MachineCommand{
		Line:         commandLine(request.Command, request.Args),
		Directory:    request.Cwd,
		Environment:  environment(request.Env),
		ApprovalWait: shellApprovalWait,
		Timeout:      kiro.commandLimit(),
	})
	if err != nil {
		return nil, err
	}
	created := &terminal{sessionID: request.SessionID, line: commandLine(request.Command, request.Args), process: process, limit: request.OutputByteLimit, moved: make(chan struct{})}
	terminalID := kiro.terminals.add(created)
	go kiro.moveWhenSlow(request.SessionID, created)
	return acp.CreateTerminalResult{TerminalID: terminalID}, nil
}

func commandLine(command string, arguments []string) string {
	if script, wrapped := powerShellScript(command, arguments); wrapped {
		return script
	}
	parts := []string{command}
	for _, argument := range arguments {
		parts = append(parts, shellQuote(argument))
	}
	return strings.Join(parts, " ")
}

func powerShellScript(command string, arguments []string) (string, bool) {
	name := strings.ToLower(strings.TrimSuffix(path.Base(strings.ReplaceAll(command, `\`, "/")), ".exe"))
	if name != "powershell" && name != "pwsh" || len(arguments) < 2 {
		return "", false
	}
	flag := strings.ToLower(arguments[len(arguments)-2])
	if flag != "-command" && flag != "-c" {
		return "", false
	}
	return arguments[len(arguments)-1], true
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func environment(variables []acp.EnvVariable) []string {
	pairs := make([]string, 0, len(variables))
	for _, variable := range variables {
		pairs = append(pairs, variable.Name+"="+variable.Value)
	}
	return pairs
}

func (kiro *Kiro) terminalOutput(params json.RawMessage) (any, error) {
	found, err := kiro.terminalFrom(params)
	if err != nil {
		return nil, err
	}
	output, truncated := tail(found.process.Output(), found.limit)
	result := acp.TerminalOutputResult{Output: string(output), Truncated: truncated}
	if found.isMoved() {
		result.Output += "\n\n" + found.movedNote
		result.ExitStatus = movedStatus()
		return result, nil
	}
	select {
	case <-found.process.Done():
		result.ExitStatus = exitStatus(found.process)
	default:
	}
	return result, nil
}

func tail(output []byte, limit int) ([]byte, bool) {
	if limit <= 0 || len(output) <= limit {
		return output, false
	}
	start := len(output) - limit
	for start < len(output) && !utf8.RuneStart(output[start]) {
		start++
	}
	return output[start:], true
}

func exitStatus(process harness.MachineProcess) *acp.TerminalExitStatus {
	code := process.ExitCode()
	return &acp.TerminalExitStatus{ExitCode: &code}
}

func (kiro *Kiro) waitForTerminal(ctx context.Context, params json.RawMessage) (any, error) {
	found, err := kiro.terminalFrom(params)
	if err != nil {
		return nil, err
	}
	select {
	case <-found.process.Done():
		return exitStatus(found.process), nil
	case <-found.moved:
		return movedStatus(), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (kiro *Kiro) killTerminal(params json.RawMessage) (any, error) {
	found, err := kiro.terminalFrom(params)
	if err != nil {
		return nil, err
	}
	found.killUnlessMoved()
	return struct{}{}, nil
}

func (kiro *Kiro) releaseTerminal(params json.RawMessage) (any, error) {
	var request acp.TerminalParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode terminal request: %w", err)
	}
	if found := kiro.terminals.remove(request.TerminalID); found != nil {
		found.killUnlessMoved()
	}
	return struct{}{}, nil
}

func (kiro *Kiro) terminalFrom(params json.RawMessage) (*terminal, error) {
	var request acp.TerminalParams
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, fmt.Errorf("decode terminal request: %w", err)
	}
	return kiro.terminals.find(request.TerminalID)
}
