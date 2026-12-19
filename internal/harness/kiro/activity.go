package kiro

import (
	"context"
	"sync"
	"time"
)

type activity struct {
	mutex    sync.Mutex
	prompts  int
	lastUsed time.Time
}

func (activity *activity) begin() {
	activity.mutex.Lock()
	defer activity.mutex.Unlock()
	activity.prompts++
	activity.lastUsed = time.Now()
}

func (activity *activity) end() {
	activity.mutex.Lock()
	defer activity.mutex.Unlock()
	activity.prompts--
	activity.lastUsed = time.Now()
}

func (activity *activity) touch() {
	activity.mutex.Lock()
	defer activity.mutex.Unlock()
	activity.lastUsed = time.Now()
}

func (activity *activity) idleSince(cutoff time.Time) bool {
	activity.mutex.Lock()
	defer activity.mutex.Unlock()
	return activity.prompts == 0 && activity.lastUsed.Before(cutoff)
}

func (activity *activity) lastUse() time.Time {
	activity.mutex.Lock()
	defer activity.mutex.Unlock()
	return activity.lastUsed
}

func (kiro *Kiro) stopIfIdleNow(ctx context.Context, cutoff time.Time) {
	if !kiro.starting.TryLock() {
		return
	}
	defer kiro.starting.Unlock()
	if kiro.process == nil || !kiro.activity.idleSince(cutoff) {
		return
	}
	kiro.stopProcess(ctx)
}

func (kiro *Kiro) stopIfIdle(ctx context.Context, cutoff time.Time) {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	if kiro.process == nil || !kiro.activity.idleSince(cutoff) {
		return
	}
	kiro.stopProcess(ctx)
}
