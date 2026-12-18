package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
)

const (
	promptGroupTaskLimit = 10
	listedGroupTaskLimit = 30
)

var errNotInThatGroup = errors.New("you are not in a group by that name; your group chats are listed in your rules")

func (service *Service) groupOfBot(ctx context.Context, botID string, name string) (store.Group, error) {
	if service.options.Groups == nil {
		return store.Group{}, errNotInThatGroup
	}
	wanted := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(name), "#"))
	for _, group := range service.options.Groups.GroupsOf(ctx, botID) {
		if group.ID == wanted || strings.ToLower(group.Name) == wanted {
			return group, nil
		}
	}
	return store.Group{}, errNotInThatGroup
}

func (service *Service) addGroupTask(ctx context.Context, botID string, groupName string, title string, notes string) (string, error) {
	group, err := service.groupOfBot(ctx, botID, groupName)
	if err != nil {
		return "", err
	}
	task, err := service.options.Threads.AddGroupTask(ctx, group.ID, title, notes)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Added %s to the list of %s. Nobody has it yet; take it with start_thread when you work on it.", thread.TaskLink(task), group.Name), nil
}

func (service *Service) listGroupTasks(ctx context.Context, botID string, groupName string) (string, error) {
	group, err := service.groupOfBot(ctx, botID, groupName)
	if err != nil {
		return "", err
	}
	tasks, err := service.options.Store.GroupTasks(ctx, group.ID, listedGroupTaskLimit)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return group.Name + " has no tasks.", nil
	}
	var builder strings.Builder
	for _, task := range tasks {
		builder.WriteString(service.groupTaskLine(ctx, task))
	}
	return builder.String(), nil
}

func (service *Service) groupTaskLine(ctx context.Context, task store.BotTask) string {
	taker := "nobody has it"
	if task.BotID != "" {
		taker = "with " + service.botName(ctx, task.BotID)
	}
	line := fmt.Sprintf("- %s (%s, %s)", thread.TaskLink(task), service.taskState(ctx, task), taker)
	if task.Notes != "" {
		line += ": " + strings.ReplaceAll(task.Notes, "\n", " ")
	}
	return line + "\n"
}

func (service *Service) groupTasksText(ctx context.Context, botID string) string {
	if service.options.Groups == nil {
		return ""
	}
	var builder strings.Builder
	for _, group := range service.options.Groups.GroupsOf(ctx, botID) {
		tasks, err := service.options.Store.OpenGroupTasks(ctx, group.ID)
		if err != nil || len(tasks) == 0 {
			continue
		}
		fmt.Fprintf(&builder, "Open tasks of the group %s (id %s):\n", group.Name, group.ID)
		for index, task := range tasks {
			if index == promptGroupTaskLimit {
				fmt.Fprintf(&builder, "(+%d more; see list_tasks with the group)\n", len(tasks)-index)
				break
			}
			builder.WriteString(service.groupTaskLine(ctx, task))
		}
	}
	return builder.String()
}

func (service *Service) canChangeTask(ctx context.Context, botID string, task store.BotTask) bool {
	if task.BotID == botID {
		return true
	}
	if task.GroupID == "" {
		return false
	}
	_, err := service.groupOfBot(ctx, botID, task.GroupID)
	return err == nil
}

func (service *Service) takeGroupTask(ctx context.Context, botID string, task store.BotTask, request string) (string, error) {
	if _, err := service.options.Threads.Take(ctx, task.ID, botID, request, startedByBot); err != nil {
		return "", err
	}
	return fmt.Sprintf(groupTaskTakenReply, thread.TaskLink(task)), nil
}

func (service *Service) untakenGroupTask(ctx context.Context, taskID string) (store.BotTask, bool) {
	if taskID == "" {
		return store.BotTask{}, false
	}
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil || task.GroupID == "" || task.BotID != "" {
		return store.BotTask{}, false
	}
	return task, true
}

func (service *Service) otherTaker(ctx context.Context, botID string, taskID string) (string, bool) {
	if taskID == "" {
		return "", false
	}
	task, err := service.options.Store.BotTask(ctx, taskID)
	if err != nil || task.GroupID == "" || task.BotID == "" || task.BotID == botID {
		return "", false
	}
	return service.botName(ctx, task.BotID), true
}
