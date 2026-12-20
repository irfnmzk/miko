package miko

import (
	"context"

	"github.com/irfnmzk/miko/internal/harness"
)

const steerHeader = "The user sent this while you were working; take it into account from here on:\n"

func (agent *Agent) CanSteer() bool {
	return true
}

func (agent *Agent) Steer(ctx context.Context, harnessSessionID string, text string) error {
	state, err := agent.state(harnessSessionID)
	if err != nil {
		return err
	}
	state.addSteer(text)
	return nil
}

func (agent *Agent) TakeBackSteers(ctx context.Context, harnessSessionID string) []string {
	state, err := agent.state(harnessSessionID)
	if err != nil {
		return nil
	}
	return state.takeSteers()
}

func (state *sessionState) addSteer(text string) {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	state.steers = append(state.steers, text)
	close(state.steered)
	state.steered = make(chan struct{})
}

func (state *sessionState) takeSteers() []string {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	taken := state.steers
	state.steers = nil
	return taken
}

func (state *sessionState) steeredSignal() <-chan struct{} {
	state.mutex.Lock()
	defer state.mutex.Unlock()
	return state.steered
}

func (current *turn) takeInSteers(ctx context.Context) error {
	steers := current.state.takeSteers()
	if len(steers) == 0 {
		return nil
	}
	messages := make([]chatMessage, 0, len(steers))
	for _, text := range steers {
		messages = append(messages, userMessage(harness.Prompt{Text: steerHeader + text}))
	}
	return current.agent.appendMessages(ctx, current.state.id, messages...)
}
