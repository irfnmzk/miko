package thread

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
)

const (
	TriggerMainChat       = "a message from your main chat"
	TriggerThreadNote     = "a note from one of your threads"
	maxMessageCharacters  = 4000
	mainChatNoticePrefix  = "From the main chat: "
	mainChatMessagePrefix = "Message from your main chat, where you talk with the user one to one:\n"
	threadNoteFormat      = "Message from your thread for task %q (task %s):\n%s"
)

var (
	errMessageEmpty   = errors.New("write the message")
	errMessageTooLong = errors.New("keep the message under 4000 characters")
	errThreadFinished = errors.New("that task is done or dropped; add a new task for new work, or the user can reopen it by replying in its thread")
)

func checkMessage(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errMessageEmpty
	}
	if len([]rune(text)) > maxMessageCharacters {
		return "", errMessageTooLong
	}
	return text, nil
}

func (service *Service) MessageFromMainChat(ctx context.Context, botID string, taskID string, text string) error {
	text, err := checkMessage(text)
	if err != nil {
		return err
	}
	task, thread, err := service.threadOfTask(ctx, botID, taskID)
	if err != nil {
		return err
	}
	if task.Status.Closed() {
		return errThreadFinished
	}
	service.options.Sessions.AddNotice(ctx, thread.SessionID, mainChatNoticePrefix+text)
	service.options.Sessions.ContinueLater(ctx, thread.SessionID, TriggerMainChat, mainChatMessagePrefix+text)
	return nil
}

func (service *Service) MessageFromThread(ctx context.Context, sessionID string, text string) error {
	text, err := checkMessage(text)
	if err != nil {
		return err
	}
	thread, found := service.OfSession(ctx, sessionID)
	if !found {
		return ErrNotAThread
	}
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil {
		return err
	}
	if task.Status.Closed() {
		return errThreadFinished
	}
	bot, err := service.options.Store.Bot(ctx, thread.BotID)
	if err != nil {
		return err
	}
	service.postToMainChat(ctx, thread, api.ThreadEventNote)
	service.options.Sessions.ContinueLater(ctx, bot.SessionID, TriggerThreadNote, fmt.Sprintf(threadNoteFormat, task.Title, task.ID, text))
	return nil
}
