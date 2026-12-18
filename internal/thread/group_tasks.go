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
	maxGroupTaskTitle = 200
	maxGroupTaskNotes = 2000
	groupTaskRequest  = "This task is on the list of the group %q. Do it here.\n\nTask: %s"
)

var (
	errGroupTaskTitle  = problem.New("Give the task a title under 200 characters.")
	errGroupTaskNotes  = problem.New("Keep the details under 2000 characters.")
	errNotInGroup      = problem.New("That bot is not in this task's group.")
	errNotAGroupTask   = problem.New("That task is not on a group's list.")
	errGroupTaskClosed = problem.New("That task is done or dropped.")
)

func takenBy(name string) error {
	return problem.New(name + " already has that task.")
}

func (service *Service) GroupTasks(ctx context.Context, groupID string) ([]api.Task, error) {
	tasks, err := service.options.Store.GroupTasks(ctx, groupID, listedTasks)
	if err != nil {
		return nil, err
	}
	listed := make([]api.Task, 0, len(tasks))
	for _, task := range tasks {
		listed = append(listed, service.groupTaskToAPI(ctx, task))
	}
	return listed, nil
}

func (service *Service) groupTaskToAPI(ctx context.Context, task store.BotTask) api.Task {
	thread, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	if err != nil {
		return service.withGroupName(ctx, service.taskToAPI(ctx, task, store.Thread{}, false, api.TaskState(task.Status)))
	}
	return service.withGroupName(ctx, service.taskToAPI(ctx, task, thread, true, service.stateIn(task, thread.SessionID, true)))
}

func (service *Service) AddGroupTask(ctx context.Context, groupID string, title string, notes string) (store.BotTask, error) {
	title = strings.TrimSpace(title)
	if title == "" || len([]rune(title)) > maxGroupTaskTitle {
		return store.BotTask{}, errGroupTaskTitle
	}
	if len([]rune(notes)) > maxGroupTaskNotes {
		return store.BotTask{}, errGroupTaskNotes
	}
	if _, err := service.options.Store.Group(ctx, groupID); err != nil {
		return store.BotTask{}, err
	}
	now := service.options.Now()
	task := store.BotTask{ID: newID()[:8], GroupID: groupID, Title: title, Notes: strings.TrimSpace(notes), Status: store.TaskTodo, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateBotTask(ctx, task); err != nil {
		return store.BotTask{}, err
	}
	service.PublishGroup(ctx, groupID)
	return task, nil
}

func (service *Service) Take(ctx context.Context, taskID string, botID string, request string, startedBy string) (store.Thread, error) {
	task, err := service.takeableTask(ctx, taskID, botID)
	if err != nil {
		return store.Thread{}, err
	}
	if err := service.options.Store.TakeGroupTask(ctx, task.ID, botID, service.options.Now()); err != nil {
		return store.Thread{}, service.whoHas(ctx, task.ID)
	}
	thread, err := service.Start(ctx, StartRequest{BotID: botID, TaskID: task.ID, Text: service.groupRequest(ctx, task, request), StartedBy: startedBy})
	if err != nil {
		service.untake(ctx, task.ID)
		return store.Thread{}, err
	}
	service.PublishGroup(ctx, task.GroupID)
	return thread, nil
}

func (service *Service) takeableTask(ctx context.Context, taskID string, botID string) (store.BotTask, error) {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if errors.Is(err, store.ErrNotFound) {
		return store.BotTask{}, errNoTask
	}
	if err != nil {
		return store.BotTask{}, err
	}
	if task.GroupID == "" {
		return store.BotTask{}, errNotAGroupTask
	}
	if task.Status.Closed() {
		return store.BotTask{}, errGroupTaskClosed
	}
	group, err := service.options.Store.Group(ctx, task.GroupID)
	if err != nil || !group.HasMember(botID) {
		return store.BotTask{}, errNotInGroup
	}
	if task.BotID != "" {
		return store.BotTask{}, service.whoHas(ctx, task.ID)
	}
	return task, nil
}

func (service *Service) whoHas(ctx context.Context, taskID string) error {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil || task.BotID == "" {
		return errNotAGroupTask
	}
	bot, err := service.options.Store.Bot(ctx, task.BotID)
	if err != nil {
		return takenBy("Another bot")
	}
	return takenBy(bot.Name)
}

func (service *Service) untake(ctx context.Context, taskID string) {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return
	}
	task.BotID = ""
	task.Status = store.TaskTodo
	task.UpdatedAt = service.options.Now()
	service.options.Store.UpdateBotTask(ctx, task)
}

func (service *Service) groupRequest(ctx context.Context, task store.BotTask, request string) string {
	group, err := service.options.Store.Group(ctx, task.GroupID)
	name := task.GroupID
	if err == nil {
		name = group.Name
	}
	text := fmt.Sprintf(groupTaskRequest, name, task.Title)
	if task.Notes != "" {
		text += "\nDetails: " + task.Notes
	}
	if strings.TrimSpace(request) != "" {
		text += "\n\n" + strings.TrimSpace(request)
	}
	return text
}

func (service *Service) PublishGroup(ctx context.Context, groupID string) {
	if groupID == "" {
		return
	}
	listed, err := service.GroupTasks(ctx, groupID)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventGroupTasksChanged, GroupID: groupID, Tasks: listed})
}

func (service *Service) groupName(ctx context.Context, groupID string) string {
	if groupID == "" {
		return ""
	}
	group, err := service.options.Store.Group(ctx, groupID)
	if err != nil {
		return ""
	}
	return group.Name
}
