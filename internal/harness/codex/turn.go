package codex

import (
	"errors"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
)

type turn struct {
	mutex       sync.Mutex
	id          string
	steers      map[string]string
	order       []string
	interrupted bool
	finished    bool
	done        chan struct{}
	stop        harness.StopReason
	err         error
}

func newTurn() *turn {
	return &turn{steers: map[string]string{}, done: make(chan struct{})}
}

func (current *turn) adopt(id string) bool {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.id == "" {
		current.id = id
	}
	return current.id == id
}

func (current *turn) turnID() string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.id
}

func (current *turn) addSteer(id string, text string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.steers[id] = text
	current.order = append(current.order, id)
}

func (current *turn) steerTaken(id string) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	delete(current.steers, id)
}

func (current *turn) untakenSteers() []string {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	untaken := []string{}
	for _, id := range current.order {
		if text, waiting := current.steers[id]; waiting {
			untaken = append(untaken, text)
		}
	}
	return untaken
}

func (current *turn) markInterrupted() {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	current.interrupted = true
}

func (current *turn) complete(info turnInfo) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	if current.finished {
		return
	}
	current.stop, current.err = outcomeOf(info, current.interrupted)
	current.finished = true
	close(current.done)
}

func (current *turn) outcome() (harness.StopReason, error) {
	current.mutex.Lock()
	defer current.mutex.Unlock()
	return current.stop, current.err
}

func outcomeOf(info turnInfo, interrupted bool) (harness.StopReason, error) {
	switch {
	case info.Status == turnInterrupted || interrupted:
		return harness.StopCancelled, nil
	case info.Status == turnCompleted:
		return harness.StopEndTurn, nil
	case info.Error != nil && info.Error.Message != "":
		return "", errors.New(info.Error.Message)
	}
	return "", errors.New("Codex stopped the turn with " + info.Status)
}
