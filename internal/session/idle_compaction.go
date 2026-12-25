package session

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	compactAfterIdle   = 30 * time.Minute
	compactFromPercent = 20
	idleCheckInterval  = time.Minute
	compactionTimeout  = 5 * time.Minute
	compactionCommand  = "compact"
)

func (service *Service) WatchIdleBotChats(ctx context.Context) {
	ticker := time.NewTicker(idleCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.CompactIdleBotChats(ctx)
		}
	}
}

func (service *Service) CompactIdleBotChats(ctx context.Context) {
	records, err := service.options.Store.Sessions(ctx)
	if err != nil {
		return
	}
	for _, record := range records {
		if service.isClosing() {
			return
		}
		if service.needsIdleCompaction(record) {
			service.compactIdleChat(ctx, record)
		}
	}
}

func (service *Service) needsIdleCompaction(record store.Session) bool {
	if record.Location != LocationBot || record.HarnessSessionID == "" {
		return false
	}
	if record.ContextPercent < compactFromPercent {
		return false
	}
	if service.options.Now().Sub(record.UpdatedAt) < compactAfterIdle {
		return false
	}
	return !service.compactedWhileIdle(record)
}

func (service *Service) compactIdleChat(ctx context.Context, record store.Session) {
	agent := service.sessionHarness(record)
	if sleeper, canSleep := agent.(harness.Sleeper); canSleep && sleeper.IsAsleep(record.HarnessSessionID) {
		return
	}
	if !offersCommand(agent.Catalog(ctx), compactionCommand) {
		return
	}
	service.hooks().ChatIdle(ctx, record)
	finished, started := service.beginCompaction(record.ID)
	if !started {
		return
	}
	defer service.endCompaction(record.ID, finished)
	if err := agent.ResumeSession(ctx, record.HarnessSessionID, service.setupFor(ctx, record)); err != nil {
		return
	}
	commandCtx, cancel := context.WithTimeout(ctx, compactionTimeout)
	defer cancel()
	if err := agent.RunCommand(commandCtx, record.HarnessSessionID, compactionCommand); err != nil {
		return
	}
	service.markCompacted(record.HarnessSessionID)
	service.rememberIdleCompaction(record)
}

func offersCommand(catalog harness.Catalog, name string) bool {
	for _, command := range catalog.SlashCommands {
		if command.Name == name {
			return true
		}
	}
	return false
}

func (service *Service) beginCompaction(sessionID string) (chan struct{}, bool) {
	service.turns.Lock()
	defer service.turns.Unlock()
	if _, running := service.running[sessionID]; running {
		return nil, false
	}
	if _, compacting := service.compacting[sessionID]; compacting {
		return nil, false
	}
	finished := make(chan struct{})
	service.compacting[sessionID] = finished
	return finished, true
}

func (service *Service) endCompaction(sessionID string, finished chan struct{}) {
	service.turns.Lock()
	defer service.turns.Unlock()
	delete(service.compacting, sessionID)
	close(finished)
}

func (service *Service) compactionInProgress(sessionID string) chan struct{} {
	service.turns.Lock()
	defer service.turns.Unlock()
	return service.compacting[sessionID]
}

func (service *Service) waitForCompaction(ctx context.Context, sessionID string) error {
	finished := service.compactionInProgress(sessionID)
	if finished == nil {
		return nil
	}
	select {
	case <-finished:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (service *Service) rememberIdleCompaction(record store.Session) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.idleCompactions[record.ID] = record.UpdatedAt
}

func (service *Service) compactedWhileIdle(record store.Session) bool {
	service.turns.Lock()
	defer service.turns.Unlock()
	compactedAt, found := service.idleCompactions[record.ID]
	return found && compactedAt.Equal(record.UpdatedAt)
}
