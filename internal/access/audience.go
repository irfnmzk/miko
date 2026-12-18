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
	case api.EventRoutinesChanged, api.EventWatchersChanged, api.EventTasksChanged:
		return false, audience.ownerOf(ctx, botOf(event))
	case api.EventBotChanged:
		audience.forget()
		return false, audience.ownerOf(ctx, botOf(event))
	case api.EventGroupChanged:
		audience.forget()
		return false, audience.ofGroup(ctx, groupOf(event))
	case api.EventGroupTasksChanged:
		return false, audience.ofGroup(ctx, groupOf(event))
	}
	audience.forget()
	return true, nil
}

func (audience *Audience) Saw(event api.Event) {
	switch event.Type {
	case api.EventGroupChanged, api.EventGroupRemoved, api.EventBotChanged, api.EventBotRemoved:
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
	bot, err := audience.store.Bot(ctx, botID)
	if err != nil {
		return nil
	}
	return []string{bot.OwnerID}
}

func (audience *Audience) ofGroup(ctx context.Context, groupID string) []string {
	memberIDs, err := audience.store.GroupAudience(ctx, groupID)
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

func groupOf(event api.Event) string {
	if event.Group != nil {
		return event.Group.ID
	}
	return event.GroupID
}
