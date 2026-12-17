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
Your thread for task %q (task %s) %s. Its last reply:
%s
</miko_thread_done>
`
	reportToUser = "Tell the user in one to three short sentences what the thread finished, or what it needs from them, and that they can open the thread to see it or reply there. Do not repeat the whole reply. If you can unblock the thread yourself, answer it with message_thread instead. When the user agrees the work is finished, mark the task done with update_task."
	userWasThere = "The user worked in the thread themselves and already read this reply, so do not report it to them. Keep it in mind for this conversation. Mark the task done with update_task only if the user said it is finished; otherwise end your turn without writing anything."
)

var userTriggers = map[string]bool{
	session.TriggerUser:            true,
	session.TriggerCardAnswered:    true,
	session.TriggerTakeoverDone:    true,
	session.TriggerTakeoverSkipped: true,
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	thread, found := service.OfSession(ctx, finished.Session.ID)
	if !found || finished.Stopped {
		return
	}
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil {
		return
	}
	reply := lastReplyText(finished)
	thread.Summary = shorten(reply, maxSummaryCharacters)
	if err := service.save(ctx, thread); err != nil {
		log.Print(err)
		return
	}
	service.touchTask(ctx, task.ID)
	service.Publish(ctx, thread.BotID)
	service.tellMainChat(ctx, thread, task, finished, reply)
}

func (service *Service) tellMainChat(ctx context.Context, thread store.Thread, task store.BotTask, finished session.FinishedTurn, reply string) {
	if err := service.countExchange(thread.ID); err != nil {
		return
	}
	bot, err := service.options.Store.Bot(ctx, thread.BotID)
	if err != nil {
		return
	}
	latest, err := service.options.Store.BotTask(ctx, task.ID)
	if err == nil {
		task = latest
	}
	if err := service.options.Store.MarkThreadReported(ctx, thread.ID, task.Status); err != nil {
		log.Print(err)
	}
	text := fmt.Sprintf(threadDoneFormat, task.Title, task.ID, howItEnded(finished), reply) + nextStep(finished)
	service.options.Sessions.ContinueLater(ctx, bot.SessionID, TriggerThreadDone, text)
}

func howItEnded(finished session.FinishedTurn) string {
	if finished.Failed {
		return "stopped with an error"
	}
	return "finished its turn"
}

func nextStep(finished session.FinishedTurn) string {
	if userTriggers[finished.Trigger] {
		return userWasThere
	}
	return reportToUser
}

func lastReplyText(finished session.FinishedTurn) string {
	if finished.LastReply == nil || finished.LastReply.Text == "" {
		return emptyReply
	}
	return shorten(finished.LastReply.Text, maxSummaryCharacters)
}
