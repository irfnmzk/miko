package codex

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

const (
	cancelWait     = 10 * time.Second
	threadFileName = "thread-id"
)

type session struct {
	codex     *Codex
	id        string
	mutex     sync.Mutex
	setup     harness.Setup
	selection harness.Selection
	threadID  string
	loadedOn  *appServer
	current   *turn
	untaken   []string
	steered   hostcli.SteerSignal
	translate *translator
}

func newSession(codex *Codex, id string, setup harness.Setup) *session {
	return &session{codex: codex, id: id, setup: setup, translate: newTranslator(id)}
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
	return current.current != nil
}

func (current *session) folder() string {
	current.mutex.Lock()
	owner := current.setup.Owner
	current.mutex.Unlock()
	if owner == "" {
		owner = "chats"
	}
	return filepath.Join(current.codex.options.Home, "bots", hostcli.SafeName(owner))
}

func (current *session) threadFile() string {
	return filepath.Join(current.codex.options.Home, "sessions", hostcli.SafeName(current.id), threadFileName)
}

func (current *session) prompt(ctx context.Context, input []userInput) (harness.StopReason, error) {
	server, started, err := current.begin(ctx)
	if err != nil {
		return "", err
	}
	model, effort := current.chosenModel()
	params := turnStartParams{ThreadID: current.thread(), Input: input, Model: model, Effort: effort, Summary: reasoningSummary, ClientUserMessageID: hostcli.NewUUID()}
	var result turnResult
	if err := server.call(ctx, methodTurnStart, params, &result); err != nil {
		current.endTurn(started)
		return "", err
	}
	started.adopt(result.Turn.ID)
	return current.wait(ctx, server, started)
}

func (current *session) compact(ctx context.Context) error {
	server, started, err := current.begin(ctx)
	if err != nil {
		return err
	}
	if err := server.call(ctx, methodCompactStart, turnParams{ThreadID: current.thread()}, nil); err != nil {
		current.endTurn(started)
		return err
	}
	_, err = current.wait(ctx, server, started)
	return err
}

func (current *session) begin(ctx context.Context) (*appServer, *turn, error) {
	server, err := current.codex.runningServer(ctx)
	if err != nil {
		return nil, nil, err
	}
	started, err := current.reserveTurn()
	if err != nil {
		return nil, nil, err
	}
	if err := current.ensureThread(ctx, server); err != nil {
		current.endTurn(started)
		return nil, nil, err
	}
	return server, started, nil
}

func (current *session) reserveTurn() (*turn, error) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.current != nil {
		return nil, fmt.Errorf("codex session %s is already answering", current.id)
	}
	current.current = newTurn()
	current.untaken = nil
	current.translate.beginTurn()
	return current.current, nil
}

func (current *session) ensureThread(ctx context.Context, server *appServer) error {
	current.mutex.Lock()
	loaded := current.loadedOn == server
	if current.threadID == "" {
		current.threadID = current.savedThread()
	}
	threadID := current.threadID
	current.mutex.Unlock()
	if loaded {
		return nil
	}
	if threadID == "" {
		return current.startThread(ctx, server)
	}
	err := current.resumeThread(ctx, server, threadID)
	if err == nil {
		return nil
	}
	log.Printf("codex: start a new thread for %s: %v", current.id, err)
	return current.startThread(ctx, server)
}

func (current *session) resumeThread(ctx context.Context, server *appServer, threadID string) error {
	params := current.threadParams()
	params.ThreadID = threadID
	var result threadResult
	if err := server.call(ctx, methodThreadResume, params, &result); err != nil {
		return err
	}
	current.bind(server, result.Thread.ID)
	return nil
}

func (current *session) startThread(ctx context.Context, server *appServer) error {
	if err := hostcli.EnsureFolder(current.folder()); err != nil {
		return err
	}
	params := current.threadParams()
	params.Model, _ = current.chosenModel()
	var result threadResult
	if err := server.call(ctx, methodThreadStart, params, &result); err != nil {
		return err
	}
	current.bind(server, result.Thread.ID)
	return current.saveThread(result.Thread.ID)
}

func (current *session) bind(server *appServer, threadID string) {
	current.mutex.Lock()
	current.threadID = threadID
	current.loadedOn = server
	current.mutex.Unlock()
	current.codex.bindThread(threadID, current)
}

func (current *session) threadParams() threadParams {
	current.mutex.Lock()
	setup := current.setup
	current.mutex.Unlock()
	servers := append([]harness.ToolServer{}, setup.ToolServers...)
	if current.codex.options.ToolServer != nil {
		servers = append(servers, current.codex.options.ToolServer(machinetools.Session{ID: current.id, Cwd: setup.Cwd, Steered: current.steered.Next}))
	}
	return threadParams{
		Cwd:                   current.folder(),
		Config:                threadConfig(servers, current.codex.currentUserServers()),
		ApprovalPolicy:        approvalNever,
		Sandbox:               sandboxReadOnly,
		DeveloperInstructions: computerPrompt(setup.Cwd),
	}
}

func (current *session) savedThread() string {
	data, err := os.ReadFile(current.threadFile())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (current *session) saveThread(threadID string) error {
	path := current.threadFile()
	if err := hostcli.EnsureFolder(filepath.Dir(path)); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(threadID), 0o600); err != nil {
		return fmt.Errorf("save codex thread: %w", err)
	}
	return nil
}

func (current *session) thread() string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.threadID
}

func (current *session) chosenModel() (string, string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.selection.Model, current.selection.Options[effortOptionID]
}

func (current *session) wait(ctx context.Context, server *appServer, started *turn) (harness.StopReason, error) {
	defer current.endTurn(started)
	select {
	case <-started.done:
		return started.outcome()
	case <-server.process.Exited():
		return "", fmt.Errorf("codex stopped during the turn")
	case <-ctx.Done():
		current.interrupt()
		return current.waitForInterrupt(server, started), nil
	}
}

func (current *session) waitForInterrupt(server *appServer, started *turn) harness.StopReason {
	select {
	case <-started.done:
	case <-server.process.Exited():
	case <-time.After(cancelWait):
	}
	return harness.StopCancelled
}

func (current *session) endTurn(finished *turn) {
	current.mutex.Lock()
	if current.current == finished {
		current.current = nil
		current.untaken = finished.untakenSteers()
	}
	cost := current.translate.endTurn()
	current.mutex.Unlock()
	current.steered.Reset()
	current.codex.touch()
	if cost > 0 {
		current.codex.emit(harness.Event{HarnessSessionID: current.id, Kind: harness.EventTurnCost, Cost: float64(cost)})
	}
}

func (current *session) steer(ctx context.Context, text string) error {
	current.mutex.Lock()
	running, server, threadID := current.current, current.loadedOn, current.threadID
	current.mutex.Unlock()
	if running == nil || server == nil || running.turnID() == "" {
		return fmt.Errorf("codex session %s is not answering", current.id)
	}
	id := hostcli.NewUUID()
	running.addSteer(id, text)
	params := turnSteerParams{ThreadID: threadID, ExpectedTurnID: running.turnID(), ClientUserMessageID: id, Input: []userInput{{Type: inputTypeText, Text: text}}}
	if err := server.call(ctx, methodTurnSteer, params, nil); err != nil {
		running.steerTaken(id)
		return err
	}
	current.steered.Fire()
	return nil
}

func (current *session) takeBackSteers() []string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	untaken := current.untaken
	current.untaken = nil
	return untaken
}

func (current *session) interrupt() {
	current.mutex.Lock()
	running, server, threadID := current.current, current.loadedOn, current.threadID
	current.mutex.Unlock()
	if running == nil || server == nil {
		return
	}
	running.markInterrupted()
	turnID := running.turnID()
	if turnID == "" {
		return
	}
	go func() {
		ctx, stop := context.WithTimeout(context.Background(), probeTimeout)
		defer stop()
		server.call(ctx, methodTurnInterrupt, turnParams{ThreadID: threadID, TurnID: turnID}, nil)
	}()
}
