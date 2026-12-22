package claude

import (
	"errors"
	"strings"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
)

type turn struct {
	mutex       sync.Mutex
	steers      map[string]bool
	interrupted bool
	finished    bool
	done        chan struct{}
	stop        harness.StopReason
	err         error
}

func newTurn() *turn {
	return &turn{steers: map[string]bool{}, done: make(chan struct{})}
}

func (current *turn) addSteer(id string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.steers[id] = true
}

func (current *turn) steerTaken(id string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	delete(current.steers, id)
}

func (current *turn) interrupt() {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.interrupted = true
	current.steers = map[string]bool{}
}

func (current *turn) wasInterrupted() bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.interrupted
}

func (current *turn) resultArrived(message streamMessage) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.finished || len(current.steers) > 0 {
		return
	}
	current.stop, current.err = outcomeOf(message, current.interrupted)
	current.finish()
}

func (current *turn) finish() {
	current.finished = true
	close(current.done)
}

func (current *turn) outcome() (harness.StopReason, error) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.stop, current.err
}

func outcomeOf(message streamMessage, interrupted bool) (harness.StopReason, error) {
	if interrupted {
		return harness.StopCancelled, nil
	}
	if message.IsError || message.Subtype != subtypeSuccess {
		return "", errors.New(problemOf(message))
	}
	return harness.StopEndTurn, nil
}

func problemOf(message streamMessage) string {
	if text := strings.TrimSpace(message.Result); text != "" {
		return text
	}
	var listed []string
	if len(message.Errors) > 0 && jsonList(message.Errors, &listed) && len(listed) > 0 {
		return strings.Join(listed, "; ")
	}
	return "Claude Code stopped with " + message.Subtype
}
