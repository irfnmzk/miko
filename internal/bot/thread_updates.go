package bot

import (
	"context"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
)

var errAskAfterHandoff = errors.New("your task is ready for review: your main chat asks the user what is next, so end your turn; if you need something to go on with the work, set your task working first")

var errCloseFromRun = errors.New("only your main chat or the user closes a task; if you think it is finished, tell your main chat with message_main_chat")

func (service *Service) tellMainChatAboutCard(ctx context.Context, botID string, card string) {
	task, found := service.taskOfThreadContext(ctx)
	if !found {
		return
	}
	service.tellMainChat(task, fmt.Sprintf("%s needs the user: %s", thread.TaskLink(task), card))
}

func (service *Service) tellMainChatAboutStatus(task store.BotTask) {
	line := fmt.Sprintf("%s is now %s.", thread.TaskLink(task), statusWord(task.Status))
	if task.Status == store.TaskBlocked && task.Notes != "" {
		line = fmt.Sprintf("%s is now blocked: %s", thread.TaskLink(task), task.Notes)
	}
	service.tellMainChat(task, line)
}

func (service *Service) tellMainChat(task store.BotTask, line string) {
	service.options.Inbox.Note(task.BotID, line)
}

func statusWord(status store.TaskStatus) string {
	if status == store.TaskReview {
		return "Ready for the user to review"
	}
	return string(status)
}

func (service *Service) threadTaskIsReady(ctx context.Context) bool {
	task, found := service.taskOfThreadContext(ctx)
	return found && task.Status == store.TaskReview
}

func (service *Service) taskOfThreadContext(ctx context.Context) (store.BotTask, bool) {
	sessionID, found := threadSessionOf(ctx)
	if !found || service.options.Threads == nil {
		return store.BotTask{}, false
	}
	record, found := service.options.Threads.OfSession(ctx, sessionID)
	if !found {
		return store.BotTask{}, false
	}
	task, err := service.options.Store.BotTask(ctx, record.TaskID)
	return task, err == nil
}
