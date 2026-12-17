package thread

import (
	"context"
	"fmt"
	"log"

	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerThreadDone = "one of your threads finished its turn"
	emptyReply        = "(it ended without a reply)"
	threadDoneFormat  = `<miko_thread_done>
Your thread %q (id %s) %s. Its last reply:
%s
</miko_thread_done>
Tell the user in one to three short sentences what the thread finished, or what it needs from them, and that they can open the thread to see it or reply there. Do not repeat the whole reply. If you can unblock the thread yourself, answer it with message_thread instead.`
)

var userTriggers = map[string]bool{
	session.TriggerUser:            true,
	session.TriggerCardAnswered:    true,
	session.TriggerTakeoverDone:    true,
	session.TriggerTakeoverSkipped: true,
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	thread, found := service.OfSession(ctx, finished.Session.ID)
	if !found || !isActive(thread.State) || finished.Stopped {
		return
	}
	reply := lastReplyText(finished)
	thread.State = store.ThreadReady
	thread.Summary = shorten(reply, maxSummaryCharacters)
	thread.ReadyAt = service.options.Now()
	if err := service.save(ctx, thread); err != nil {
		log.Print(err)
		return
	}
	if userTriggers[finished.Trigger] {
		return
	}
	service.tellMainChat(ctx, thread, finished, reply)
}

func (service *Service) tellMainChat(ctx context.Context, thread store.Thread, finished session.FinishedTurn, reply string) {
	if err := service.countExchange(thread.ID); err != nil {
		return
	}
	bot, err := service.options.Store.Bot(ctx, thread.BotID)
	if err != nil {
		return
	}
	if err := service.options.Store.MarkThreadReported(ctx, thread.ID, thread.State); err != nil {
		log.Print(err)
	}
	text := fmt.Sprintf(threadDoneFormat, thread.Title, thread.ID, howItEnded(finished), reply)
	service.options.Sessions.ContinueLater(ctx, bot.SessionID, TriggerThreadDone, text)
}

func howItEnded(finished session.FinishedTurn) string {
	if finished.Failed {
		return "stopped with an error"
	}
	return "finished its turn"
}

func lastReplyText(finished session.FinishedTurn) string {
	if finished.LastReply == nil || finished.LastReply.Text == "" {
		return emptyReply
	}
	return shorten(finished.LastReply.Text, maxSummaryCharacters)
}
