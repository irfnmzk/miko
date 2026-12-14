package session

import (
	"context"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) PostRoutineResult(ctx context.Context, sessionID string, routineName string, text string) error {
	if _, err := service.options.Store.Session(ctx, sessionID); err != nil {
		return err
	}
	message := service.newItem(sessionID, store.ItemMessage)
	message.Role = store.RoleAssistant
	message.Text = strings.TrimSpace(text)
	message.Payload = encode(messagePayload{Routine: routineName})
	if err := service.addItem(ctx, message); err != nil {
		return err
	}
	service.publishSession(ctx, sessionID)
	return nil
}
