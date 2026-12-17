package vault

import (
	"context"

	"github.com/irfnmzk/miko/internal/store"
)

type Chat struct {
	ChatSessionID string
	BotSessionID  string
	CardPosted    func(text string)
}

type chatKey struct{}

func WithChat(ctx context.Context, chat Chat) context.Context {
	return context.WithValue(ctx, chatKey{}, chat)
}

func chatOf(ctx context.Context, bot store.Bot) Chat {
	if chat, found := ctx.Value(chatKey{}).(Chat); found && chat.BotSessionID != "" {
		return chat
	}
	return Chat{ChatSessionID: bot.SessionID, BotSessionID: bot.SessionID}
}
