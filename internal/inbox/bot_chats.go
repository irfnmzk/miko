package inbox

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func ForBotChats(database *store.Store, sessions *session.Service, delay time.Duration) *Service {
	return NewService(Options{
		Delay: delay,
		MainChat: func(ctx context.Context, botID string) (string, error) {
			record, err := database.Bot(ctx, botID)
			return record.SessionID, err
		},
		IsRunning: sessions.IsRunning,
		StartTurn: sessions.ContinueLater,
	})
}
