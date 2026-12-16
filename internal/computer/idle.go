package computer

import (
	"context"
	"sync"
	"time"
)

const DefaultIdleAfter = 30 * time.Minute

type usage struct {
	mutex    sync.Mutex
	lastUsed time.Time
}

func (computer *Computer) markUsed() {
	computer.use.mutex.Lock()
	defer computer.use.mutex.Unlock()
	computer.use.lastUsed = computer.options.Now()
}

func (computer *Computer) idleFor() time.Duration {
	computer.use.mutex.Lock()
	defer computer.use.mutex.Unlock()
	return computer.options.Now().Sub(computer.use.lastUsed)
}

func (computer *Computer) hasRunningCommands() bool {
	computer.runs.Lock()
	defer computer.runs.Unlock()
	return len(computer.running) > 0
}

func (computer *Computer) isIdle() bool {
	return !computer.options.Standalone && !computer.hasRunningCommands() && computer.idleFor() >= computer.options.IdleAfter
}

func (computer *Computer) stopIfIdle(ctx context.Context) bool {
	if !computer.isIdle() {
		return false
	}
	if computer.options.BeforeStop != nil && !computer.options.BeforeStop(ctx) {
		return false
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	if !computer.isIdle() {
		return false
	}
	if err := computer.stopContainer(ctx); err != nil {
		return false
	}
	computer.replaceAwake(nil, computer.options.Now())
	return true
}
