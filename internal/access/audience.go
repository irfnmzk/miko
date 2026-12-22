package access

import (
	"context"
	"sync"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type Audience struct {
	store    *store.Store
	mutex    sync.Mutex
	sessions map[string][]string
}

func NewAudience(database *store.Store) *Audience {
	return &Audience{store: database, sessions: map[string][]string{}}
}

func (audience *Audience) Of(event api.Event) (everyone bool, memberIDs []string) {
	ctx := context.Background()
	switch event.Type {
	case api.EventSessionChanged, api.EventItemAdded, api.EventItemUpdated, api.EventItemDelta:
		return false, audience.ofSession(ctx, event.SessionID)
	case api.EventRoutinesChanged, api.EventWatchersChanged:
		return false, audience.ownerOf(ctx, botOf(event))
	case api.EventTasksChanged:
		return false, audience.ofBot(ctx, botOf(event))
	case api.EventBotChanged, api.EventBotRemoved:
		audience.forget()
		return false, audience.ofBot(ctx, botOf(event))
	}
	audience.forget()
	return true, nil
}

func (audience *Audience) Saw(event api.Event) {
	if event.Type == api.EventBotChanged || event.Type == api.EventBotRemoved {
		audience.forget()
	}
}

func (audience *Audience) ofSession(ctx context.Context, sessionID string) []string {
	audience.mutex.Lock()
	cached, found := audience.sessions[sessionID]
	audience.mutex.Unlock()
	if found {
		return cached
	}
	memberIDs, err := audience.store.SessionAudience(ctx, sessionID)
	if err != nil {
		return nil
	}
	audience.mutex.Lock()
	audience.sessions[sessionID] = memberIDs
	audience.mutex.Unlock()
	return memberIDs
}

func (audience *Audience) ownerOf(ctx context.Context, botID string) []string {
	memberIDs, err := audience.store.BotOwnerAudience(ctx, botID)
	if err != nil {
		return nil
	}
	return memberIDs
}

func (audience *Audience) ofBot(ctx context.Context, botID string) []string {
	memberIDs, err := audience.store.BotAudience(ctx, botID)
	if err != nil {
		return nil
	}
	return memberIDs
}

func (audience *Audience) forget() {
	audience.mutex.Lock()
	defer audience.mutex.Unlock()
	audience.sessions = map[string][]string{}
}

func botOf(event api.Event) string {
	if event.Bot != nil {
		return event.Bot.ID
	}
	return event.BotID
}
