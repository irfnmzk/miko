package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/thread"
)

const (
	maxCardText    = 120
	maxCardChoices = 4
	maxChoiceText  = 40
	cardEndTurn    = "The user sees your card. End your turn now and write nothing more; you get a new message when they answer. The card does not expire."
)

var addTaskSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "title": {"type": "string", "description": "What needs doing, in a few words."},
    "notes": {"type": "string", "description": "Optional details: who asked, where you are, what is next."},
    "group": {"type": "string", "description": "Only for work a group asked for: the group's name or id. The task goes on that group's list, where anyone in it can see it and a member bot takes it."}
  },
  "required": ["title"]
}`)

var updateTaskSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "id": {"type": "string", "description": "The task id from your task list."},
    "status": {"type": "string", "enum": ["todo", "working", "review", "blocked", "done", "dropped"], "description": "working while you work on it, review when the work is done and waits for the user to look, blocked when something other than the user holds it up, done or dropped when it ends."},
    "title": {"type": "string", "description": "A new title, when the work turned out to be something else than the title says: a few words."},
    "summary": {"type": "string", "description": "One short line the user sees under the task in the task list: where it stands or what came out of it."},
    "notes": {"type": "string", "description": "Replaces the notes: progress, or what it is blocked on."},
    "branch": {"type": "string", "description": "The git branch this task works on now, like miko/fix-login. The user sees it on the task. Set it when you switch to another branch; empty clears it."},
    "until": {"type": "string", "description": "Only for blocked: when to check again, like 2026-12-20T10:00 in the user's local time. You are woken then."}
  },
  "required": ["id"]
}`)

var threadTaskSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "status": {"type": "string", "enum": ["working", "review", "blocked"], "description": "working while you work on it, review when the work is done and waits for the user to look, blocked when something other than the user holds it up."},
    "title": {"type": "string", "description": "A new title, when the work turned out to be something else than the title says: a few words."},
    "summary": {"type": "string", "description": "One short line the user sees under the task in the task list: what you found or made. Required with review."},
    "notes": {"type": "string", "description": "Replaces the notes: progress, or what it is blocked on."},
    "branch": {"type": "string", "description": "The git branch this task works on now, like miko/fix-login. The user sees it on the task. Set it when you switch to another branch; empty clears it."},
    "until": {"type": "string", "description": "Only for blocked: when to check again, like 2026-12-20T10:00 in the user's local time. You are woken then."}
  }
}`)

var listTasksSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "group": {"type": "string", "description": "A group's name or id, to list that group's tasks instead of yours."}
  }
}`)

var requestApprovalSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "action": {"type": "string", "description": "One line, starting with a verb, naming the exact thing and target, under 15 words. Example: Send invoice INV-12 to ana@example.com"}
  },
  "required": ["action"]
}`)

var askUserSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "question": {"type": "string", "description": "One short question, under 15 words. Example: Which plan for the team?"},
    "choices": {"type": "array", "items": {"type": "string"}, "description": "Optional 2 to 4 answers to tap, each 1 to 4 words. The user can always write their own."}
  },
  "required": ["question"]
}`)

func (box toolbox) taskTools() []mcp.Tool {
	tools := allTaskTools()
	if box.threadID == "" {
		return tools
	}
	kept := []mcp.Tool{{Name: "update_task", Description: "Change this thread's task: working while you work on it, review when the work is done and waits for the user, blocked when something other than the user holds it up. Also renames it, and sets the one-line summary the user sees under it in the task list. Only your main chat or the user closes it.", InputSchema: threadTaskSchema}}
	for _, tool := range tools {
		if tool.Name != "add_task" && tool.Name != "update_task" {
			kept = append(kept, tool)
		}
	}
	return kept
}

func closesTask(status string) bool {
	return status == string(store.TaskDone) || status == string(store.TaskDropped)
}

func allTaskTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "add_task", Description: "Add a task to your task list: work you have taken on that will not be done in this turn. The user sees the list next to your chat.", InputSchema: addTaskSchema},
		{Name: "update_task", Description: "Change one of your tasks: set it working when you start on it here, mark it done or dropped when it ends (that also finishes its thread), rename it, update its notes or the one-line summary the user sees under it in the task list, or set it blocked on something other than the user, optionally with a time to check again.", InputSchema: updateTaskSchema},
		{Name: "list_tasks", Description: "List your recent tasks, including finished ones.", InputSchema: listTasksSchema},
		{Name: "request_approval", Description: "Ask the user to allow one action before you do it. Shows Allow and Deny on a card. Use it for payments, sending anything outside (emails, posts, messages to people, pushing to a shared repository), deleting things, and anything the user asked to check first.", InputSchema: requestApprovalSchema},
		{Name: "ask_user", Description: "Ask the user something you need from them: a decision, a missing detail, a confirmation. Shows a question card with optional choices; the user can always write their own answer.", InputSchema: askUserSchema},
	}
}

func (box toolbox) callTaskTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	var input struct {
		ID       string   `json:"id"`
		Title    *string  `json:"title"`
		Group    string   `json:"group"`
		Notes    *string  `json:"notes"`
		Summary  *string  `json:"summary"`
		Branch   *string  `json:"branch"`
		Status   string   `json:"status"`
		Until    string   `json:"until"`
		Action   string   `json:"action"`
		Question string   `json:"question"`
		Choices  []string `json:"choices"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	if box.threadID != "" && name == "add_task" {
		return "", errTaskListMainChat
	}
	if box.threadID != "" && name == "ask_user" && box.service.threadTaskIsReady(ctx) {
		return "", errAskAfterHandoff
	}
	if box.runSessionID != "" && name == "update_task" && closesTask(input.Status) {
		return "", errCloseFromRun
	}
	if box.threadID != "" && name == "update_task" {
		return box.updateThreadTask(ctx, taskChange{Status: input.Status, Title: input.Title, Notes: input.Notes, Summary: input.Summary, Branch: input.Branch, Until: input.Until})
	}
	switch name {
	case "add_task":
		if input.Group != "" {
			return box.service.addGroupTask(ctx, box.botID, input.Group, valueOf(input.Title), valueOf(input.Notes))
		}
		task, err := box.service.AddTask(ctx, box.botID, valueOf(input.Title), valueOf(input.Notes))
		return "Added task " + task.ID + ": " + thread.TaskLink(task) + ".", err
	case "update_task":
		task, err := box.service.UpdateTask(ctx, box.botID, taskChange{ID: input.ID, Status: input.Status, Title: input.Title, Notes: input.Notes, Summary: input.Summary, Branch: input.Branch, Until: input.Until})
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s is %s.", thread.TaskLink(task), task.Status), err
	case "list_tasks":
		if input.Group != "" {
			return box.service.listGroupTasks(ctx, box.botID, input.Group)
		}
		return box.listTasks(ctx)
	case "request_approval":
		return cardEndTurn, box.service.postCard(ctx, box.botID, store.ItemApproval, input.Action, nil)
	}
	return cardEndTurn, box.service.postCard(ctx, box.botID, store.ItemQuestion, input.Question, input.Choices)
}

func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (box toolbox) listTasks(ctx context.Context) (string, error) {
	tasks, err := box.service.options.Store.BotTasks(ctx, box.botID, listedTaskLimit)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return "You have no tasks.", nil
	}
	var builder strings.Builder
	for _, task := range tasks {
		builder.WriteString(box.service.taskLine(ctx, task))
	}
	return builder.String(), nil
}

func (service *Service) postCard(ctx context.Context, botID string, kind store.ItemKind, text string, choices []string) error {
	text = strings.TrimSpace(text)
	if err := checkCard(text, choices); err != nil {
		return err
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return err
	}
	chatSessionID := service.cardChat(ctx, bot)
	request := session.CardRequest{ChatSessionID: chatSessionID, BotSessionID: service.botSession(ctx, bot), BotID: botID, Text: text, Choices: cleanChoices(choices)}
	if kind == store.ItemApproval {
		_, err = service.options.Sessions.RequestApproval(ctx, request)
	} else {
		_, err = service.options.Sessions.AskUser(ctx, request)
	}
	if err != nil {
		return err
	}
	service.tellMainChatAboutCard(ctx, botID, text)
	service.publish(ctx, bot)
	service.publishGroupOfChat(ctx, chatSessionID)
	return nil
}

func (service *Service) cardChat(ctx context.Context, bot store.Bot) string {
	if sessionID, found := threadSessionOf(ctx); found {
		return sessionID
	}
	origin := service.options.Sessions.RunningOrigin(bot.SessionID)
	if !origin.IsGroup() {
		return bot.SessionID
	}
	record, err := service.options.Store.Group(ctx, origin.GroupID)
	if err != nil {
		return bot.SessionID
	}
	return record.SessionID
}

func (service *Service) publishGroupOfChat(ctx context.Context, chatSessionID string) {
	if service.options.Groups != nil {
		service.options.Groups.PublishOfSession(ctx, chatSessionID)
	}
}

func checkCard(text string, choices []string) error {
	if text == "" || len([]rune(text)) > maxCardText {
		return errors.New("keep the card to one line under 120 characters; the user reads it at a glance")
	}
	if len(choices) > maxCardChoices {
		return errors.New("give at most 4 choices")
	}
	for _, choice := range choices {
		if len([]rune(strings.TrimSpace(choice))) > maxChoiceText {
			return errors.New("keep each choice to a few words, under 40 characters")
		}
	}
	return nil
}

func cleanChoices(choices []string) []string {
	cleaned := []string{}
	for _, choice := range choices {
		if trimmed := strings.TrimSpace(choice); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}
