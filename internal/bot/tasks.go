package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
)

const (
	maxTaskTitle      = 200
	maxTaskNotes      = 2000
	maxTaskSummary    = 300
	maxTaskBranch     = 200
	maxOpenTasks      = 50
	promptTaskLimit   = 20
	promptTaskBytes   = 3 << 10
	listedTaskLimit   = 30
	taskTimeLayout    = "2006-01-02T15:04"
	taskCheckInterval = time.Minute
	TriggerTaskDue    = "a blocked task is due for a check"
)

var validTaskStatus = map[store.TaskStatus]bool{
	store.TaskTodo:    true,
	store.TaskWorking: true,
	store.TaskReview:  true,
	store.TaskBlocked: true,
	store.TaskDone:    true,
	store.TaskDropped: true,
}

type taskChange struct {
	ID      string
	Status  string
	Title   *string
	Notes   *string
	Summary *string
	Branch  *string
	Until   string
}

func (service *Service) AddTask(ctx context.Context, botID string, title string, notes string) (store.BotTask, error) {
	title = strings.TrimSpace(title)
	if title == "" || len([]rune(title)) > maxTaskTitle {
		return store.BotTask{}, errors.New("give the task a title under 200 characters")
	}
	if len([]rune(notes)) > maxTaskNotes {
		return store.BotTask{}, errors.New("keep the notes under 2000 characters")
	}
	open, err := service.options.Store.OpenBotTasks(ctx, botID)
	if err != nil {
		return store.BotTask{}, err
	}
	if len(open) >= maxOpenTasks {
		return store.BotTask{}, errors.New("you have 50 open tasks; finish or drop some first")
	}
	now := service.options.Now()
	task := store.BotTask{ID: newID()[:8], BotID: botID, Title: title, Notes: strings.TrimSpace(notes), Status: store.TaskTodo, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateBotTask(ctx, task); err != nil {
		return store.BotTask{}, err
	}
	service.publishTasks(ctx, botID)
	return task, nil
}

func (service *Service) taskToStart(ctx context.Context, botID string, taskID string, title string) (store.BotTask, error) {
	if taskID == "" {
		return service.AddTask(ctx, botID, title, "")
	}
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil || task.BotID != botID {
		return store.BotTask{}, fmt.Errorf("you have no task %s", taskID)
	}
	if task.Status.Closed() {
		return store.BotTask{}, errors.New("that task is done or dropped; add a new task for new work")
	}
	return task, nil
}
func (service *Service) canChangeTask(ctx context.Context, botID string, task store.BotTask) bool {
	return task.BotID == botID
}

func (service *Service) UpdateTask(ctx context.Context, botID string, change taskChange) (store.BotTask, error) {
	task, err := service.options.Store.BotTask(ctx, change.ID)
	if err != nil || !service.canChangeTask(ctx, botID, task) {
		return store.BotTask{}, fmt.Errorf("you have no task %s", change.ID)
	}
	wasClosed := task.Status.Closed()
	oldTitle := task.Title
	if err := applyTaskChange(&task, change, service.options.Now()); err != nil {
		return store.BotTask{}, err
	}
	closing := !wasClosed && task.Status.Closed()
	task.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateBotTask(ctx, task); err != nil {
		return store.BotTask{}, err
	}
	if task.Title != oldTitle && service.options.Threads != nil {
		service.options.Threads.Renamed(ctx, task)
	}
	service.afterTaskChange(ctx, task, closing)
	return task, nil
}

func (service *Service) afterTaskChange(ctx context.Context, task store.BotTask, closing bool) {
	threads := service.options.Threads
	if threads == nil {
		return
	}
	if closing {
		threads.TaskClosed(ctx, task, api.ThreadEventFinished)
	}
	threads.Publish(ctx, task.BotID)
}

func applyTaskWords(task *store.BotTask, change taskChange) error {
	if change.Title != nil {
		title := strings.TrimSpace(*change.Title)
		if title == "" || len([]rune(title)) > maxTaskTitle {
			return errors.New("the title needs 1 to 200 characters")
		}
		task.Title = title
	}
	if change.Summary != nil {
		if len([]rune(*change.Summary)) > maxTaskSummary {
			return errors.New("keep the summary under 300 characters: one short line")
		}
		task.Summary = strings.TrimSpace(*change.Summary)
	}
	if change.Branch != nil {
		branch := strings.TrimSpace(*change.Branch)
		if len([]rune(branch)) > maxTaskBranch || strings.ContainsAny(branch, " \t\n") {
			return errors.New("give the branch name only, like miko/fix-login, under 200 characters")
		}
		task.Branch = branch
	}
	return nil
}

func applyTaskChange(task *store.BotTask, change taskChange, now time.Time) error {
	if err := applyTaskWords(task, change); err != nil {
		return err
	}
	if change.Notes != nil {
		if len([]rune(*change.Notes)) > maxTaskNotes {
			return errors.New("keep the notes under 2000 characters")
		}
		task.Notes = strings.TrimSpace(*change.Notes)
	}
	if change.Status != "" {
		status := store.TaskStatus(change.Status)
		if !validTaskStatus[status] {
			return errors.New("status must be todo, working, review, blocked, done or dropped")
		}
		task.Status = status
	}
	task.WakeAt = time.Time{}
	if change.Until == "" {
		return nil
	}
	if task.Status != store.TaskBlocked {
		return errors.New("until only applies to a blocked task")
	}
	wakeAt, err := time.ParseInLocation(taskTimeLayout, change.Until, time.Local)
	if err != nil {
		return errors.New("until must look like 2026-12-20T10:00, in the user's local time")
	}
	if !wakeAt.After(now) {
		return errors.New("until must be in the future")
	}
	task.WakeAt = wakeAt
	return nil
}

func (service *Service) tasksText(ctx context.Context, botID string) string {
	open, err := service.options.Store.OpenBotTasks(ctx, botID)
	if err != nil || len(open) == 0 {
		return ""
	}
	var builder strings.Builder
	for index, task := range open {
		line := service.taskLine(ctx, task)
		if index >= promptTaskLimit || builder.Len()+len(line) > promptTaskBytes {
			fmt.Fprintf(&builder, "(+%d more; see list_tasks)\n", len(open)-index)
			break
		}
		builder.WriteString(line)
	}
	return builder.String()
}

func (service *Service) taskLine(ctx context.Context, task store.BotTask) string {
	line := fmt.Sprintf("- %s (%s", thread.TaskLink(task), service.taskState(ctx, task))
	if service.taskHasThread(ctx, task) {
		line += ", in a thread"
	}
	if !task.WakeAt.IsZero() {
		line += ", check again " + task.WakeAt.In(time.Local).Format(taskTimeLayout)
	}
	line += ")"
	if task.Notes != "" {
		line += ": " + strings.ReplaceAll(task.Notes, "\n", " ")
	}
	return line + "\n"
}

func (service *Service) taskState(ctx context.Context, task store.BotTask) string {
	if service.options.Threads == nil {
		return string(task.Status)
	}
	return strings.ReplaceAll(string(service.options.Threads.StateOf(ctx, task)), "_", " ")
}

func (service *Service) taskHasThread(ctx context.Context, task store.BotTask) bool {
	_, err := service.options.Store.ThreadOfTask(ctx, task.ID)
	return err == nil
}

func (service *Service) WatchTasks(ctx context.Context) {
	ticker := time.NewTicker(taskCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.WakeDueTasks(ctx)
		}
	}
}

func (service *Service) WakeDueTasks(ctx context.Context) {
	due, err := service.options.Store.DueBotTasks(ctx, service.options.Now())
	if err != nil {
		return
	}
	for _, task := range due {
		service.wakeForTask(ctx, task)
	}
}

func (service *Service) wakeForTask(ctx context.Context, task store.BotTask) {
	bot, err := service.options.Store.Bot(ctx, task.BotID)
	if err != nil || !bot.ArchivedAt.IsZero() {
		return
	}
	task.WakeAt = time.Time{}
	task.UpdatedAt = service.options.Now()
	if service.options.Store.UpdateBotTask(ctx, task) != nil {
		return
	}
	if thread, err := service.options.Store.ThreadOfTask(ctx, task.ID); err == nil {
		text := fmt.Sprintf("Your task is due for a check:\n%sSee whether it can go on now, and keep working on it here.", service.taskLine(ctx, task))
		service.options.Sessions.ContinueLater(ctx, thread.SessionID, TriggerTaskDue, text)
		return
	}
	text := fmt.Sprintf("Your blocked task is due for a check:\n%sSee whether it can go on now. Update it with update_task (working, done, or blocked with a new until). Tell the user only if they need to know.", service.taskLine(ctx, task))
	service.options.Sessions.ContinueLater(ctx, bot.SessionID, TriggerTaskDue, text)
}

var threadTaskStatus = map[string]bool{"": true, "working": true, "review": true, "blocked": true}

func (box toolbox) updateThreadTask(ctx context.Context, change taskChange) (string, error) {
	if change.Status != "" && !threadTaskStatus[change.Status] {
		return "", errThreadClosesNoTask
	}
	if change.Status == string(store.TaskReview) && strings.TrimSpace(valueOf(change.Summary)) == "" {
		return "", errReadyNeedsSummary
	}
	record, err := box.service.options.Store.Thread(ctx, box.threadID)
	if err != nil {
		return "", err
	}
	change.ID = record.TaskID
	before, err := box.service.options.Store.BotTask(ctx, record.TaskID)
	if err != nil {
		return "", err
	}
	task, err := box.service.UpdateTask(ctx, box.botID, change)
	if err != nil {
		return "", err
	}
	if task.Status != before.Status || (task.Status == store.TaskBlocked && task.Notes != before.Notes) {
		box.service.tellMainChatAboutStatus(task)
	}
	return fmt.Sprintf("Your task is %s.", task.Status), nil
}
