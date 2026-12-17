package thread

import (
	"context"
	"log"
	"strings"

	"github.com/irfnmzk/miko/internal/session"
)

const emptyReply = "(it ended without a reply)"

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	thread, found := service.OfSession(ctx, finished.Session.ID)
	if !found || finished.Stopped {
		return
	}
	thread.Summary = lastReplyText(finished)
	if err := service.save(ctx, thread); err != nil {
		log.Print(err)
		return
	}
	service.touchTask(ctx, thread.TaskID)
	service.Publish(ctx, thread.BotID)
}

func lastReplyText(finished session.FinishedTurn) string {
	if finished.LastReply == nil || finished.LastReply.Text == "" {
		return emptyReply
	}
	return shorten(finished.LastReply.Text, maxSummaryCharacters)
}

func shorten(text string, limit int) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "…"
}
