package thread

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	TriggerStarted       = "your main chat started this thread"
	UntitledTask         = "New task"
	maxOpenThreads       = 10
	maxRequestCharacters = 8000
)

var (
	errNoThread          = errors.New("that task has no thread")
	errTaskHasThread     = errors.New("that task already runs in a thread; send it more work with message_thread")
	errTaskClosed        = errors.New("that task is done or dropped; add a new task for new work")
	errTaskClosedForUser = problem.New("This task is already finished.")
	errFirstMessageEmpty = problem.New("Write the first message.")
	errRequestEmpty      = problem.New("A thread needs the full request: what to do and every detail it needs.")
	errRequestTooLong    = problem.New("Keep the request under 8000 characters.")
	errTooManyThreads    = problem.New(fmt.Sprintf("This bot already has %d open threads, the most it may have. Finish one first.", maxOpenThreads))
)

type StartRequest struct {
	BotID     string
	TaskID    string
	Text      string
	StartedBy string
}

func (service *Service) Start(ctx context.Context, request StartRequest) (store.Thread, error) {
	text, err := checkRequest(request.Text)
	if err != nil {
		return store.Thread{}, err
	}
	task, err := service.startableTask(ctx, request.BotID, request.TaskID)
	if err != nil {
		return store.Thread{}, err
	}
	if err := service.checkRoom(ctx, request.BotID); err != nil {
		return store.Thread{}, err
	}
	thread, err := service.create(ctx, task, request.StartedBy)
	if err != nil {
		return store.Thread{}, err
	}
	if err := service.setStatus(ctx, &task, store.TaskWorking); err != nil {
		return store.Thread{}, err
	}
	mention := api.ThreadMention{ID: thread.ID, TaskID: thread.TaskID, BotID: thread.BotID, Title: thread.Title, Event: api.ThreadEventRequest}
	service.options.Sessions.PostThreadRequest(ctx, thread.SessionID, mention, text)
	if err := service.options.Sessions.StartHiddenTurn(ctx, thread.SessionID, TriggerStarted, text); err != nil {
		return store.Thread{}, err
	}
	service.postToMainChat(ctx, thread, api.ThreadEventStarted)
	service.postToGroup(ctx, task, thread)
	service.Publish(ctx, thread.BotID)
	return thread, nil
}

func (service *Service) StartFromUser(ctx context.Context, botID string, startedBy string, first api.SendMessageRequest) (api.Task, error) {
	if isEmptyMessage(first) {
		return api.Task{}, errFirstMessageEmpty
	}
	if err := service.checkRoom(ctx, botID); err != nil {
		return api.Task{}, err
	}
	now := service.options.Now()
	task := store.BotTask{ID: newID()[:8], BotID: botID, Title: titleFromMessage(first.Text), Status: store.TaskTodo, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateBotTask(ctx, task); err != nil {
		return api.Task{}, err
	}
	thread, err := service.create(ctx, task, startedBy)
	if err != nil {
		return api.Task{}, err
	}
	service.noteUserAction(task, "started the new task {task} in a thread")
	return service.sendFirst(ctx, task, thread, first)
}

func (service *Service) OpenForTask(ctx context.Context, taskID string, startedBy string, first api.SendMessageRequest) (api.Task, error) {
	if isEmptyMessage(first) {
		return api.Task{}, errFirstMessageEmpty
	}
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return api.Task{}, err
	}
	if thread, err := service.options.Store.ThreadOfTask(ctx, task.ID); err == nil {
		return service.sendFirst(ctx, task, thread, first)
	}
	if task.Status.Closed() {
		return api.Task{}, errTaskClosedForUser
	}
	if err := service.checkRoom(ctx, task.BotID); err != nil {
		return api.Task{}, err
	}
	thread, err := service.create(ctx, task, startedBy)
	if err != nil {
		return api.Task{}, err
	}
	service.noteUserAction(task, "started a thread for {task}")
	return service.sendFirst(ctx, task, thread, first)
}

func (service *Service) sendFirst(ctx context.Context, task store.BotTask, thread store.Thread, first api.SendMessageRequest) (api.Task, error) {
	if _, err := service.options.Sessions.SendMessage(ctx, thread.SessionID, first); err != nil {
		return api.Task{}, err
	}
	service.Publish(ctx, task.BotID)
	return service.Task(ctx, task.ID)
}

func isEmptyMessage(message api.SendMessageRequest) bool {
	return strings.TrimSpace(message.Text) == "" && len(message.AttachmentIDs) == 0
}

func titleFromMessage(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	if line == "" {
		return UntitledTask
	}
	return shorten(line, titleFromMessageLength)
}

func checkRequest(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errRequestEmpty
	}
	if len([]rune(text)) > maxRequestCharacters {
		return "", errRequestTooLong
	}
	return text, nil
}

func (service *Service) startableTask(ctx context.Context, botID string, taskID string) (store.BotTask, error) {
	task, err := service.taskOfBot(ctx, botID, taskID)
	if err != nil {
		return store.BotTask{}, err
	}
	if task.Status.Closed() {
		return store.BotTask{}, errTaskClosed
	}
	if _, err := service.options.Store.ThreadOfTask(ctx, task.ID); err == nil {
		return store.BotTask{}, errTaskHasThread
	}
	return task, nil
}

func (service *Service) checkRoom(ctx context.Context, botID string) error {
	open, err := service.openCount(ctx, botID)
	if err != nil {
		return err
	}
	if open >= maxOpenThreads {
		return errTooManyThreads
	}
	return nil
}

func (service *Service) openCount(ctx context.Context, botID string) (int, error) {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return 0, err
	}
	open := 0
	for _, thread := range threads {
		if service.isOpen(ctx, thread) {
			open++
		}
	}
	return open, nil
}

func (service *Service) isOpen(ctx context.Context, thread store.Thread) bool {
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	return err == nil && !task.Status.Closed()
}

func (service *Service) create(ctx context.Context, task store.BotTask, startedBy string) (store.Thread, error) {
	bot, err := service.options.Store.Bot(ctx, task.BotID)
	if err != nil {
		return store.Thread{}, err
	}
	chat, err := service.options.Store.Session(ctx, bot.SessionID)
	if err != nil {
		return store.Thread{}, fmt.Errorf("find bot chat: %w", err)
	}
	record, err := service.options.Sessions.CreateRunSession(ctx, chat, task.Title)
	if err != nil {
		return store.Thread{}, fmt.Errorf("create thread session: %w", err)
	}
	now := service.options.Now()
	thread := store.Thread{
		ID:        newID(),
		BotID:     task.BotID,
		SessionID: record.ID,
		TaskID:    task.ID,
		Title:     task.Title,
		StartedBy: startedBy,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := service.options.Store.CreateThread(ctx, thread); err != nil {
		return store.Thread{}, err
	}
	return thread, nil
}
