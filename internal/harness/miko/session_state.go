package miko

import (
	"context"
	"errors"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
)

var errBusy = errors.New("this chat is still answering")

type sessionState struct {
	id        string
	running   sync.Mutex
	mutex     sync.Mutex
	setup     harness.Setup
	tools     *botTools
	stop      context.CancelFunc
	usage     contextUsage
	reasoning string
	steers    []string
	steered   chan struct{}
}

type contextUsage struct {
	tokens       int
	messageCount int
}

func newSessionState(id string, setup harness.Setup) *sessionState {
	return &sessionState{id: id, setup: setup, steered: make(chan struct{})}
}

func (state *sessionState) run(ctx context.Context, work func(ctx context.Context) (harness.StopReason, error)) (harness.StopReason, error) {
	if !state.running.TryLock() {
		return "", errBusy
	}
	defer state.running.Unlock()
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	state.mutex.Lock()
	state.stop = stop
	state.mutex.Unlock()
	return work(runCtx)
}

func (state *sessionState) cancel() {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	if state.stop != nil {
		state.stop()
	}
}

func (state *sessionState) replaceSetup(setup harness.Setup) {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	changed := !sameToolServers(state.setup.ToolServers, setup.ToolServers)
	state.setup = setup
	if changed && state.tools != nil {
		state.tools.close()
		state.tools = nil
	}
}

func sameToolServers(left []harness.ToolServer, right []harness.ToolServer) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].URL != right[index].URL || !sameHeaders(left[index].Headers, right[index].Headers) {
			return false
		}
	}
	return true
}

func sameHeaders(left []harness.Header, right []harness.Header) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func (state *sessionState) currentSetup() harness.Setup {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	return state.setup
}

func (state *sessionState) botTools(ctx context.Context) (*botTools, error) {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	if state.tools != nil {
		return state.tools, nil
	}
	tools, err := connectBotTools(ctx, state.setup.ToolServers)
	if err != nil {
		return nil, err
	}
	state.tools = tools
	return tools, nil
}

func (state *sessionState) closeTools() {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	if state.tools != nil {
		state.tools.close()
		state.tools = nil
	}
}

func (state *sessionState) setReasoning(level string) {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	state.reasoning = level
}

func (state *sessionState) chosenReasoning() string {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	return state.reasoning
}
