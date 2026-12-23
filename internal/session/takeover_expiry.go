package session

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TakeoverLifetime      = 30 * time.Minute
	takeoverCheckInterval = time.Minute
	expiredTakeoverNote   = "Your request for the user to take over your screen expired unanswered after 30 minutes: %s"
)

func (service *Service) WatchTakeovers(ctx context.Context) {
	ticker := time.NewTicker(takeoverCheckInterval)
	defer ticker.Stop()
	for {
		service.ExpireTakeovers(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) ExpireTakeovers(ctx context.Context) {
	requests, err := service.options.Store.ItemsOfKind(ctx, store.ItemTakeover)
	if err != nil {
		return
	}
	cutoff := service.options.Now().Add(-TakeoverLifetime)
	for _, request := range requests {
		if decodeTakeover(request.Payload).State != api.TakeoverPending || request.CreatedAt.After(cutoff) {
			continue
		}
		if service.settleTakeover(ctx, request, api.TakeoverExpired) == nil {
			service.publishSession(ctx, request.SessionID)
			note := formatNote(expiredTakeoverNote, request.Text)
			service.wakeForCard(ctx, request.ID, CardAnswer{Note: note}, func() { service.addNote(takeoverBotSession(request), note) })
		}
	}
}

func (service *Service) addNote(sessionID string, note string) {
	service.turns.Lock()
	defer service.turns.Unlock()
	service.notes[sessionID] = append(service.notes[sessionID], note)
}

func (service *Service) takeNotes(sessionID string) []string {
	service.turns.Lock()
	defer service.turns.Unlock()
	notes := service.notes[sessionID]
	delete(service.notes, sessionID)
	return notes
}

func (service *Service) BotsWithOpenTakeover(ctx context.Context) []string {
	requests, err := service.options.Store.ItemsOfKind(ctx, store.ItemTakeover)
	if err != nil {
		return nil
	}
	bots := []string{}
	seen := map[string]bool{}
	for _, request := range requests {
		if decodeTakeover(request.Payload).State != api.TakeoverPending {
			continue
		}
		botID := service.takeoverBot(ctx, request)
		if botID == "" || seen[botID] {
			continue
		}
		seen[botID] = true
		bots = append(bots, botID)
	}
	return bots
}

func (service *Service) takeoverBot(ctx context.Context, request store.Item) string {
	if botID := decodeTakeover(request.Payload).BotID; botID != "" {
		return botID
	}
	record, err := service.options.Store.Session(ctx, request.SessionID)
	if err != nil {
		return ""
	}
	return record.BotID
}
