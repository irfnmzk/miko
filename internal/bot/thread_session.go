package bot

import (
	"context"

	"github.com/irfnmzk/miko/internal/store"
)

type threadSessionKey struct{}

func withThreadSession(ctx context.Context, sessionID string) context.Context {
	return context.WithValue(ctx, threadSessionKey{}, sessionID)
}

func threadSessionOf(ctx context.Context) (string, bool) {
	sessionID, found := ctx.Value(threadSessionKey{}).(string)
	return sessionID, found && sessionID != ""
}

func (service *Service) botSession(ctx context.Context, bot store.Bot) string {
	if sessionID, found := threadSessionOf(ctx); found {
		return sessionID
	}
	return bot.SessionID
}
