package kiro

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

func (kiro *Kiro) moveCommandsToBackground(ctx context.Context, harnessSessionID string) {
	if kiro.options.Background == nil {
		return
	}
	for _, running := range kiro.terminals.ofSession(harnessSessionID) {
		kiro.moveToBackground(ctx, harnessSessionID, running, true)
	}
}

func (kiro *Kiro) moveWhenSlow(harnessSessionID string, running *terminal) {
	if kiro.options.Background == nil {
		return
	}
	timer := time.NewTimer(kiro.foregroundLimit())
	defer timer.Stop()
	select {
	case <-running.process.Done():
	case <-running.moved:
	case <-timer.C:
		kiro.moveToBackground(context.Background(), harnessSessionID, running, false)
	}
}

func (kiro *Kiro) foregroundLimit() time.Duration {
	if kiro.options.Foreground > 0 {
		return kiro.options.Foreground
	}
	return harness.ForegroundLimit
}

func (kiro *Kiro) commandLimit() time.Duration {
	if kiro.options.Background == nil {
		return 0
	}
	return harness.BackgroundLimit
}

func (kiro *Kiro) moveToBackground(ctx context.Context, harnessSessionID string, running *terminal, steered bool) {
	running.moving.Lock()
	defer running.moving.Unlock()
	if running.isMoved() || running.hasExited() {
		return
	}
	jobID, err := kiro.options.Background(ctx, harnessSessionID, running.line, running.process)
	if err != nil {
		return
	}
	running.movedNote = harness.MovedNote(jobID, steered)
	close(running.moved)
}

func (running *terminal) isMoved() bool {
	select {
	case <-running.moved:
		return true
	default:
		return false
	}
}

func (running *terminal) hasExited() bool {
	select {
	case <-running.process.Done():
		return true
	default:
		return false
	}
}

func movedStatus() *acp.TerminalExitStatus {
	code := 0
	return &acp.TerminalExitStatus{ExitCode: &code}
}
