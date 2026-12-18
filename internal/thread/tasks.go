package thread

import (
	"context"
	"errors"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

const listedTasks = 100

var errNoTask = errors.New("you have no task with that id; your task list shows them")

func (service *Service) Tasks(ctx context.Context, botID string) ([]api.Task, error) {
	tasks, err := service.options.Store.BotTasks(ctx, botID, listedTasks)
	if err != nil {
		return nil, err
	}
	threads := service.threadsByTask(ctx, botID)
	mainChat := service.mainChatOf(ctx, botID)
	listed := make([]api.Task, 0, len(tasks))
	for _, task := range tasks {
		thread, found := threads[task.ID]
		sessionID := mainChat
		if found {
			sessionID = thread.SessionID
		}
		state := service.stateIn(task, sessionID, found)
		if task.GroupID != "" && state != api.TaskWorking {
			continue
		}
		listed = append(listed, service.withGroupName(ctx, service.taskToAPI(ctx, task, thread, found, state)))
	}
	return listed, nil
}

func (service *Service) mainChatOf(ctx context.Context, botID string) string {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return ""
	}
	return bot.SessionID
}

func (service *Service) Task(ctx context.Context, taskID string) (api.Task, error) {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return api.Task{}, err
	}
	thread, err := service.options.Store.ThreadOfTask(ctx, taskID)
	return service.withGroupName(ctx, service.taskToAPI(ctx, task, thread, err == nil, service.StateOf(ctx, task))), nil
}

func (service *Service) threadsByTask(ctx context.Context, botID string) map[string]store.Thread {
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	byTask := map[string]store.Thread{}
	if err != nil {
		return byTask
	}
	for _, thread := range threads {
		byTask[thread.TaskID] = thread
	}
	return byTask
}

func (service *Service) taskToAPI(ctx context.Context, task store.BotTask, thread store.Thread, hasThread bool, state api.TaskState) api.Task {
	listed := api.Task{
		ID:        task.ID,
		BotID:     task.BotID,
		GroupID:   task.GroupID,
		Title:     task.Title,
		Notes:     task.Notes,
		Summary:   task.Summary,
		Branch:    task.Branch,
		State:     state,
		CreatedAt: formatTime(task.CreatedAt),
		UpdatedAt: formatTime(task.UpdatedAt),
	}
	if hasThread {
		listed.Thread = &api.TaskThread{
			ID:        thread.ID,
			SessionID: thread.SessionID,
			Summary:   thread.Summary,
			StartedBy: thread.StartedBy,
			Cleaned:   thread.Cleaned(),
			Worktrees: service.taskWorktrees(ctx, task),
		}
	}
	return listed
}

func (service *Service) taskWorktrees(ctx context.Context, task store.BotTask) []api.TaskWorktree {
	listed := []api.TaskWorktree{}
	if service.options.Worktrees == nil {
		return listed
	}
	for _, open := range service.options.Worktrees.Of(ctx, task.BotID, task.ID) {
		listed = append(listed, api.TaskWorktree{Repo: open.Repo, Branch: open.Branch, Base: open.Base})
	}
	return listed
}

func (service *Service) withGroupName(ctx context.Context, task api.Task) api.Task {
	task.GroupName = service.groupName(ctx, task.GroupID)
	if task.Thread != nil {
		task.Thread.LastReply = service.lastReply(ctx, task.Thread.SessionID)
	}
	return task
}

func (service *Service) lastReply(ctx context.Context, sessionID string) string {
	at, err := service.options.Store.LastReplyAt(ctx, sessionID)
	if err != nil || at.IsZero() {
		return ""
	}
	return formatTime(at)
}

func (service *Service) StateOf(ctx context.Context, task store.BotTask) api.TaskState {
	thread, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	if err == nil {
		return service.stateIn(task, thread.SessionID, true)
	}
	return service.stateIn(task, service.mainChatOf(ctx, task.BotID), false)
}

func (service *Service) stateIn(task store.BotTask, sessionID string, inThread bool) api.TaskState {
	if task.Status.Closed() {
		return api.TaskState(task.Status)
	}
	running := service.options.Sessions.IsRunning(sessionID)
	if running && (inThread || task.Status == store.TaskWorking) {
		return api.TaskWorking
	}
	if task.Status == store.TaskWorking {
		return api.TaskNeedsYou
	}
	return api.TaskState(task.Status)
}

func (service *Service) taskOfBot(ctx context.Context, botID string, taskID string) (store.BotTask, error) {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && task.BotID != botID) {
		return store.BotTask{}, errNoTask
	}
	return task, err
}

func (service *Service) threadOfTask(ctx context.Context, botID string, taskID string) (store.BotTask, store.Thread, error) {
	task, err := service.taskOfBot(ctx, botID, taskID)
	if err != nil {
		return store.BotTask{}, store.Thread{}, err
	}
	thread, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	if errors.Is(err, store.ErrNotFound) {
		return store.BotTask{}, store.Thread{}, errNoThread
	}
	return task, thread, err
}

func (service *Service) setStatus(ctx context.Context, task *store.BotTask, status store.TaskStatus) error {
	task.Status = status
	if status != store.TaskBlocked {
		task.WakeAt = time.Time{}
	}
	task.UpdatedAt = service.options.Now()
	return service.options.Store.UpdateBotTask(ctx, *task)
}

func (service *Service) touchTask(ctx context.Context, taskID string) {
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil {
		return
	}
	task.UpdatedAt = service.options.Now()
	service.options.Store.UpdateBotTask(ctx, task)
}

func (service *Service) Publish(ctx context.Context, botID string) {
	if botID == "" {
		return
	}
	listed, err := service.Tasks(ctx, botID)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventTasksChanged, BotID: botID, Tasks: listed})
	for _, groupID := range service.groupsWithTasksOf(ctx, botID) {
		service.PublishGroup(ctx, groupID)
	}
}

func (service *Service) PublishTask(ctx context.Context, task store.BotTask) {
	service.Publish(ctx, task.BotID)
	if task.BotID == "" {
		service.PublishGroup(ctx, task.GroupID)
	}
}

func (service *Service) groupsWithTasksOf(ctx context.Context, botID string) []string {
	tasks, err := service.options.Store.BotTasks(ctx, botID, listedTasks)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	groups := []string{}
	for _, task := range tasks {
		if task.GroupID != "" && !seen[task.GroupID] {
			seen[task.GroupID] = true
			groups = append(groups, task.GroupID)
		}
	}
	return groups
}
