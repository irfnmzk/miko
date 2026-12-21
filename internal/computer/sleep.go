package computer

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
)

const (
	DesktopIdleMinutes  = 15
	desktopTickInterval = 15 * time.Second
	sleepingExitCode    = 3
)

var ErrComputerSleeping = problem.New("The computer is sleeping. Wake it up first.")

type DesktopListener func(botID string)

type KeepAwake func(ctx context.Context) []string

type desktopStates struct {
	mutex     sync.Mutex
	awake     map[string]time.Time
	listener  DesktopListener
	keepAwake KeepAwake
}

func (computer *Computer) SetKeepAwake(keepAwake KeepAwake) {
	computer.desktops.mutex.Lock()
	defer computer.desktops.mutex.Unlock()
	computer.desktops.keepAwake = keepAwake
}

func (computer *Computer) botsToKeepAwake(ctx context.Context) []string {
	computer.desktops.mutex.Lock()
	keepAwake := computer.desktops.keepAwake
	computer.desktops.mutex.Unlock()
	if keepAwake == nil {
		return nil
	}
	valid := []string{}
	for _, botID := range keepAwake(ctx) {
		if botIDPattern.MatchString(botID) {
			valid = append(valid, botID)
		}
	}
	return valid
}

func (computer *Computer) SetDesktopListener(listener DesktopListener) {
	computer.desktops.mutex.Lock()
	defer computer.desktops.mutex.Unlock()
	computer.desktops.listener = listener
}

func (computer *Computer) IsAwake(botID string) bool {
	if computer.options.PC {
		return false
	}
	computer.desktops.mutex.Lock()
	defer computer.desktops.mutex.Unlock()
	_, awake := computer.desktops.awake[botID]
	return awake
}

func (computer *Computer) Attach(ctx context.Context, botID string, token string) error {
	if computer.options.PC {
		return ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) || !botIDPattern.MatchString(token) {
		return errors.New("invalid bot or screen token")
	}
	state, err := computer.containerState(ctx)
	if err != nil {
		return err
	}
	if !state.running {
		computer.markAsleep(botID)
		return ErrComputerSleeping
	}
	computer.markUsed()
	_, err = computer.inside(ctx, nil, execution{}, "miko-desktop", "attach", botID, token)
	if isSleepingAnswer(err) {
		computer.markAsleep(botID)
		return ErrComputerSleeping
	}
	if err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("attach to desktop: %w", err)
	}
	computer.markAwake(botID)
	return nil
}

func isSleepingAnswer(err error) bool {
	return err != nil && exitCodeOf(err) == sleepingExitCode
}

func (computer *Computer) WatchDesktops(ctx context.Context) {
	if computer.options.PC {
		return
	}
	ticker := time.NewTicker(desktopTickInterval)
	defer ticker.Stop()
	for {
		computer.tickDesktops(ctx)
		select {
		case <-ctx.Done():
			return
		case <-computer.closed:
			return
		case <-ticker.C:
		}
	}
}

func (computer *Computer) tickDesktops(ctx context.Context) {
	startedAt := time.Now()
	state, err := computer.containerState(ctx)
	if err != nil {
		return
	}
	if !state.running {
		computer.replaceAwake(nil, startedAt)
		return
	}
	keepAwake := computer.botsToKeepAwake(ctx)
	command := append([]string{"miko-desktop", "tick", strconv.Itoa(DesktopIdleMinutes)}, keepAwake...)
	output, err := computer.inside(ctx, nil, execution{}, command...)
	if err != nil {
		return
	}
	awake := strings.Fields(string(output))
	computer.replaceAwake(awake, startedAt)
	if len(awake) > 0 || len(keepAwake) > 0 {
		computer.markUsed()
	}
	computer.stopIfIdle(ctx)
}

func (computer *Computer) markAwake(botID string) {
	computer.desktops.mutex.Lock()
	_, wasAwake := computer.desktops.awake[botID]
	computer.desktops.awake[botID] = time.Now()
	listener := computer.desktops.listener
	computer.desktops.mutex.Unlock()
	if !wasAwake && listener != nil {
		listener(botID)
	}
}

func (computer *Computer) markAsleep(botID string) {
	computer.desktops.mutex.Lock()
	_, wasAwake := computer.desktops.awake[botID]
	delete(computer.desktops.awake, botID)
	listener := computer.desktops.listener
	computer.desktops.mutex.Unlock()
	if wasAwake && listener != nil {
		listener(botID)
	}
}

func (computer *Computer) replaceAwake(awakeBots []string, checkedAt time.Time) {
	computer.desktops.mutex.Lock()
	changed := []string{}
	reported := map[string]bool{}
	for _, botID := range awakeBots {
		reported[botID] = true
		if _, known := computer.desktops.awake[botID]; !known {
			computer.desktops.awake[botID] = checkedAt
			changed = append(changed, botID)
		}
	}
	for botID, wokeAt := range computer.desktops.awake {
		if reported[botID] || wokeAt.After(checkedAt) {
			continue
		}
		delete(computer.desktops.awake, botID)
		changed = append(changed, botID)
	}
	listener := computer.desktops.listener
	computer.desktops.mutex.Unlock()
	if listener == nil {
		return
	}
	for _, botID := range changed {
		listener(botID)
	}
}
