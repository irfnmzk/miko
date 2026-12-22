package claude

import (
	"context"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	cancelWait         = 10 * time.Second
	missingSession     = "No conversation found"
	sessionAlreadyUsed = "already in use"
)

type session struct {
	claude    *Claude
	id        string
	mutex     sync.Mutex
	setup     harness.Setup
	selection harness.Selection
	resumable bool
	process   *cliProcess
	model     string
	effort    string
	translate *translator
	costBase  float64
	current   *turn
	steered   steerSignal
	lastUsed  time.Time
}

func newSession(claude *Claude, id string, setup harness.Setup, resumable bool) *session {
	return &session{claude: claude, id: id, setup: setup, resumable: resumable, translate: newTranslator(id), lastUsed: claude.options.Now()}
}

func (current *session) folder() string {
	owner := current.setup.Owner
	if owner == "" {
		owner = "chats"
	}
	return filepath.Join(current.claude.options.Home, "bots", safeName(owner))
}

func (current *session) configPath() string {
	return filepath.Join(current.claude.options.Home, "sessions", safeName(current.id), mcpConfigName)
}

func (current *session) run(ctx context.Context, content any) (harness.StopReason, error) {
	for attempt := 0; ; attempt++ {
		reason, err, retry := current.runOnce(ctx, content)
		if !retry || attempt > 0 {
			return reason, err
		}
	}
}

func (current *session) runOnce(ctx context.Context, content any) (harness.StopReason, error, bool) {
	process, started, err := current.begin(ctx)
	if err != nil {
		return "", err, false
	}
	if err := process.send(newUserMessage(content, "")); err != nil {
		current.endTurn(started)
		return "", err, false
	}
	return current.wait(ctx, process, started)
}

func (current *session) begin(ctx context.Context) (*cliProcess, *turn, error) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.current != nil {
		return nil, nil, fmt.Errorf("claude session %s is already answering", current.id)
	}
	process, err := current.ensureProcess(ctx)
	if err != nil {
		return nil, nil, err
	}
	current.current = newTurn()
	current.lastUsed = current.claude.options.Now()
	return process, current.current, nil
}

func (current *session) wait(ctx context.Context, process *cliProcess, started *turn) (harness.StopReason, error, bool) {
	defer current.endTurn(started)
	select {
	case <-started.done:
		reason, err := started.outcome()
		return reason, err, false
	case <-process.exited:
		return current.exitedDuringTurn(process)
	case <-ctx.Done():
		current.cancel(started)
		return current.waitForCancel(process, started), nil, false
	}
}

func (current *session) exitedDuringTurn(process *cliProcess) (harness.StopReason, error, bool) {
	problem := strings.TrimSpace(process.problem())
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.process = nil
	switch {
	case strings.Contains(problem, missingSession) && current.resumable:
		current.resumable = false
		return "", nil, true
	case strings.Contains(problem, sessionAlreadyUsed) && !current.resumable:
		current.resumable = true
		return "", nil, true
	}
	if problem == "" {
		problem = "it exited without saying why"
	}
	return "", fmt.Errorf("claude stopped: %s", lastLines(problem, 5)), false
}

func (current *session) waitForCancel(process *cliProcess, started *turn) harness.StopReason {
	select {
	case <-started.done:
	case <-process.exited:
	case <-time.After(cancelWait):
		current.stopProcess(context.Background())
	}
	return harness.StopCancelled
}

func (current *session) endTurn(finished *turn) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.current == finished {
		current.current = nil
	}
	current.steered.reset()
	current.lastUsed = current.claude.options.Now()
}

func (current *session) ensureProcess(ctx context.Context) (*cliProcess, error) {
	if current.process != nil && current.process.alive() {
		return current.process, current.applySelection(ctx, current.process)
	}
	process, err := current.startProcess()
	if err != nil {
		return nil, err
	}
	current.process = process
	return process, nil
}

func (current *session) startProcess() (*cliProcess, error) {
	command, found := current.claude.command()
	if !found {
		return nil, fmt.Errorf("claude is not installed; install it with %s", installCommandFor())
	}
	plan := current.plan()
	if err := writeMCPConfig(plan.configPath, plan.toolServers); err != nil {
		return nil, err
	}
	if err := ensureFolder(current.folder()); err != nil {
		return nil, err
	}
	process, err := startProcess(launch{
		command:     command,
		arguments:   cliArguments(plan),
		directory:   current.folder(),
		environment: current.claude.environment(),
		logs:        current.claude.options.Logs,
		deliver:     current.deliver,
	})
	if err != nil {
		return nil, err
	}
	current.model, current.effort = plan.model, plan.effort
	current.costBase = 0
	current.translate = newTranslator(current.id)
	return process, nil
}

func (current *session) plan() startPlan {
	servers := append([]harness.ToolServer{}, current.setup.ToolServers...)
	if current.claude.options.ToolServer != nil {
		servers = append(servers, current.claude.options.ToolServer(machinetools.Session{ID: current.id, Cwd: current.setup.Cwd, Steered: current.steered.next}))
	}
	return startPlan{
		sessionID:   current.id,
		resume:      current.resumable,
		model:       current.selection.Model,
		effort:      current.selection.Options[effortOptionID],
		cwd:         current.setup.Cwd,
		toolServers: servers,
		configPath:  current.configPath(),
	}
}

func (current *session) applySelection(ctx context.Context, process *cliProcess) error {
	model := current.selection.Model
	if model != "" && model != current.model {
		if _, err := process.control(ctx, map[string]any{"subtype": controlSetModel, "model": model}); err != nil {
			return err
		}
		current.model = model
	}
	effort := current.selection.Options[effortOptionID]
	if effort != "" && effort != current.effort {
		request := map[string]any{"subtype": controlApplySettings, "settings": map[string]any{"effortLevel": effort}}
		if _, err := process.control(ctx, request); err != nil {
			return err
		}
		current.effort = effort
	}
	return nil
}

func (current *session) deliver(message streamMessage) {
	current.mutex.Lock()
	running := current.current
	translate := current.translate
	current.mutex.Unlock()
	if message.Type == typeUser && message.IsReplay && running != nil {
		running.steerTaken(message.UUID)
	}
	if message.Type == typeRateLimitEvent {
		current.claude.limits.update(message.RateLimitInfo)
	}
	for _, event := range translate.events(message) {
		current.claude.emit(event)
	}
	if message.Type == typeResult {
		current.resultArrived(message, translate, running)
	}
}

func (current *session) resultArrived(message streamMessage, translate *translator, running *turn) {
	current.mutex.Lock()
	cost := message.TotalCostUSD - current.costBase
	current.costBase = message.TotalCostUSD
	current.resumable = true
	current.mutex.Unlock()
	translate.rememberWindow(message.ModelUsage)
	for _, event := range translate.contextEvents() {
		current.claude.emit(event)
	}
	if cost > 0 {
		current.claude.emit(harness.Event{HarnessSessionID: current.id, Kind: harness.EventTurnCost, Cost: cost})
	}
	if running == nil {
		return
	}
	if message.IsError || running.wasInterrupted() {
		for _, event := range translate.unfinishedTools(statusFailed) {
			current.claude.emit(event)
		}
	}
	running.resultArrived(message)
}

func (current *session) steer(text string) error {
	current.mutex.Lock()
	running, process := current.current, current.process
	current.mutex.Unlock()
	if running == nil || process == nil {
		return fmt.Errorf("claude session %s is not answering", current.id)
	}
	id := newUUID()
	running.addSteer(id)
	message := newUserMessage(text, id)
	message.Priority = "next"
	if err := process.send(message); err != nil {
		running.steerTaken(id)
		return err
	}
	current.steered.fire()
	return nil
}

func (current *session) cancel(running *turn) {
	current.mutex.Lock()
	process := current.process
	current.mutex.Unlock()
	if running == nil || process == nil {
		return
	}
	running.interrupt()
	go func() {
		ctx, stop := context.WithTimeout(context.Background(), controlTimeout)
		defer stop()
		process.control(ctx, map[string]any{"subtype": controlInterrupt, "cancel_queued": true})
	}()
}

func (current *session) runningTurn() *turn {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.current
}

func (current *session) idleSince(now time.Time) time.Duration {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.current != nil || current.process == nil {
		return 0
	}
	return now.Sub(current.lastUsed)
}

func (current *session) stopProcess(ctx context.Context) {
	current.mutex.Lock()
	process := current.process
	current.process = nil
	current.mutex.Unlock()
	if process != nil {
		process.stop(ctx)
	}
}

func newUserMessage(content any, id string) userMessage {
	if id == "" {
		id = newUUID()
	}
	return userMessage{Type: typeUser, UUID: id, Message: userContent{Role: "user", Content: content}}
}

func newUUID() string {
	random := make([]byte, 16)
	rand.Read(random)
	random[6] = random[6]&0x0f | 0x40
	random[8] = random[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", random[0:4], random[4:6], random[6:8], random[8:10], random[10:16])
}

func lastLines(text string, count int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	return strings.Join(lines, "\n")
}
