package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) PostRoutineResult(ctx context.Context, sessionID string, routineName string, text string) error {
	return service.postStandingResult(ctx, sessionID, messagePayload{Routine: routineName}, text)
}

func (service *Service) PostWatcherResult(ctx context.Context, sessionID string, watcherName string, text string) error {
	return service.postStandingResult(ctx, sessionID, messagePayload{Watcher: watcherName}, text)
}

func (service *Service) postStandingResult(ctx context.Context, sessionID string, payload messagePayload, text string) error {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return err
	}
	message := service.newItem(sessionID, store.ItemMessage)
	message.Role = store.RoleAssistant
	message.Text = strings.TrimSpace(text)
	message.Payload = encode(payload)
	if err := service.addItem(ctx, message); err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	return nil
}
