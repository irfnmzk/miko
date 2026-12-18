package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/thread"
	"github.com/irfnmzk/miko/internal/worktree"
)

const (
	threadStartedReply  = "Started %s in its own thread. The chat already shows the user a line for it; tell them in one short sentence what it will do and that you will report back, naming it by its task, not as a thread."
	groupTaskTakenReply = "Took %s from the group's list into a thread. The group already shows a line for it; post there only if the work will take a while. The thread posts the result in the group."
	threadMessageSent   = "Sent. The thread reads it after its current turn."
	threadStopped       = "Stopped the thread's current turn. Its task stays open; the user can reply in it or finish it."
	threadCleanedUp     = "Cleaned up the task: it had no worktrees left."
	threadNoteSent      = "Sent to your main chat. It reads it right away; an answer, if any, comes back here as a message."
)

var (
	errThreadsUnavailable = errors.New("threads are not available")
	errOnlyMainChat       = errors.New("only your main chat starts and manages threads")
	errMainChatOnly       = errors.New("only your main chat changes your soul, job and skills; propose the change to it with message_main_chat")
	errTaskListMainChat   = errors.New("only your main chat adds tasks; suggest new ones to it with message_main_chat")
	errReadyNeedsSummary  = errors.New("add a summary when you set review: one short line of what you found or made, shown under the task in the task list")
	errThreadClosesNoTask = errors.New("set your task working, review or blocked; only your main chat or the user marks it done or dropped")
)

var startThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "task": {"type": "string", "description": "The id of a task in your list to run in the thread. Leave it out to add a new task with the title below."},
    "title": {"type": "string", "description": "For a new task: a short title the user recognizes, under 80 characters. Example: Fix login redirect"},
    "request": {"type": "string", "description": "What the thread should do, written as the full request with every detail it needs: it starts without this conversation. Say what done means."}
  },
  "required": ["request"]
}`)

var messageThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "task": {"type": "string", "description": "The id of the task whose thread gets the message."},
    "text": {"type": "string", "description": "What to tell the thread."}
  },
  "required": ["task", "text"]
}`)

var messageMainChatSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "text": {"type": "string", "description": "The message, with everything your main chat needs to act on it: results, file paths, links. A thread keeps its pages in the thread."}
  },
  "required": ["text"]
}`)

var readThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "task": {"type": "string", "description": "The id of the task that runs in the thread."},
    "cursor": {"type": "string", "description": "Where to start reading, as an earlier read_thread result gave it. Leave it out for the latest messages."}
  },
  "required": ["task"]
}`)

var taskIDSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "task": {"type": "string", "description": "The id of the task that runs in the thread."}
  },
  "required": ["task"]
}`)

func (box toolbox) threadTools() []mcp.Tool {
	if box.service.options.Threads == nil {
		return nil
	}
	if box.threadID != "" {
		return nil
	}
	return []mcp.Tool{
		{Name: "start_thread", Description: "Start a task in a new thread: a separate chat of yours where the work runs while you keep talking to the user here. Use it for anything more than a quick answer or one small edit, without asking first. Adds the task when you give a title instead of a task id, or takes a task from a group's list.", InputSchema: startThreadSchema},
		{Name: "message_thread", Description: "Send the thread of one of your open tasks more work on that task or a message: something the user asked here, or an answer to its note. It reads it after its current turn.", InputSchema: messageThreadSchema},
		{Name: "read_thread", Description: "Read the chat of one of your task's threads to check its progress or find its results: its request, the user's and its own messages, your messages to it, its tool calls and cards. Without a cursor it gives the latest messages; follow the cursors it gives to read the rest.", InputSchema: readThreadSchema},
		{Name: "stop_thread", Description: "Stop the current turn of a task's thread when it is going wrong. The task stays open.", InputSchema: taskIDSchema},
		{Name: "clean_up_thread", Description: "Clean up a done or dropped task: removes its worktrees, and deletes their branches when merged or fully pushed. Refuses while a worktree has uncommitted changes. Its chat and your files stay.", InputSchema: taskIDSchema},
	}
}

func (box toolbox) inThread(ctx context.Context) context.Context {
	if box.threadID == "" {
		return ctx
	}
	record, err := box.service.options.Store.Thread(ctx, box.threadID)
	if err != nil {
		return ctx
	}
	return withThreadSession(ctx, record.SessionID)
}

func (box toolbox) callThreadTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	threads := box.service.options.Threads
	if threads == nil {
		return "", errThreadsUnavailable
	}
	var input struct {
		Task    string `json:"task"`
		Title   string `json:"title"`
		Request string `json:"request"`
		Text    string `json:"text"`
		Cursor  string `json:"cursor"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	if box.threadID != "" {
		return "", errOnlyMainChat
	}
	switch name {
	case "start_thread":
		return box.service.startThread(ctx, box.botID, input.Task, input.Title, input.Request)
	case "message_thread":
		return threadMessageSent, threads.MessageFromMainChat(ctx, box.botID, input.Task, input.Text)
	case "read_thread":
		return threads.Read(ctx, box.botID, input.Task, input.Cursor)
	case "stop_thread":
		return threadStopped, threads.StopOfBot(ctx, box.botID, input.Task)
	}
	closed, err := threads.CleanUp(ctx, box.botID, input.Task)
	return cleanedUpText(closed), err
}

func cleanedUpText(closed []worktree.Closed) string {
	if len(closed) == 0 {
		return threadCleanedUp
	}
	lines := make([]string, 0, len(closed))
	for _, one := range closed {
		lines = append(lines, closedText(one))
	}
	return strings.Join(lines, "\n")
}

func messageMainChatTool() mcp.Tool {
	return mcp.Tool{Name: "message_main_chat", Description: "Send a message to your main chat, where you talk with the user one to one. It wakes your main chat at once. Nothing else you write here reaches it.", InputSchema: messageMainChatSchema}
}

func (box toolbox) messageMainChat(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with a text string")
	}
	if box.runSessionID != "" {
		return box.service.messageMainChatFromRun(ctx, box.botID, box.runSessionID, input.Text)
	}
	sessionID, found := threadSessionOf(ctx)
	if !found || box.service.options.Threads == nil {
		return "", errNoMainChatHere
	}
	return threadNoteSent, box.service.options.Threads.MessageFromThread(ctx, sessionID, input.Text)
}

func (service *Service) startThread(ctx context.Context, botID string, taskID string, title string, request string) (string, error) {
	if group, found := service.untakenGroupTask(ctx, taskID); found {
		return service.takeGroupTask(ctx, botID, group, request)
	}
	if taker, found := service.otherTaker(ctx, botID, taskID); found {
		return "", fmt.Errorf("%s already has that task", taker)
	}
	task, err := service.taskToStart(ctx, botID, taskID, title)
	if err != nil {
		return "", err
	}
	if _, err := service.options.Threads.Start(ctx, thread.StartRequest{BotID: botID, TaskID: task.ID, Text: request, StartedBy: startedByBot}); err != nil {
		return "", err
	}
	return fmt.Sprintf(threadStartedReply, thread.TaskLink(task)), nil
}
