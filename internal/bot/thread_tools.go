package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/thread"
)

const (
	startTaskThreadTool = "start_task_thread"
	threadProposed      = "The user sees a card asking to run task %s in a new thread. End your turn now and write nothing more. If they tap Yes, the thread starts and you get a message. If they write to you instead, the card closes and their message is the answer: do the task here, leave it as todo for later, or do what they ask."
	threadStartedReply  = "Started a thread for task %s (%s). The chat already shows the user a line for it; tell them in one short sentence what it will do and that you will report back."
	threadMessageSent   = "Sent. The thread reads it after its current turn."
	threadStopped       = "Stopped the thread's current turn. Its task stays open; the user can reply in it or finish it."
	threadCleanedUp     = "Removed the thread's folder, its worktrees and its merged branches."
	threadNoteSent      = "Sent to your main chat. It reads it right away; an answer comes back here as a message."
)

var (
	errThreadsUnavailable = errors.New("threads are not available")
	errOnlyMainChat       = errors.New("only your main chat starts and manages threads")
	errMainChatOnly       = errors.New("only your main chat changes your soul, job and skills; propose the change to it with message_main_chat")
	errTaskListMainChat   = errors.New("only your main chat changes your task list; your last reply reaches your main chat on its own; suggest new tasks to it with message_main_chat")
)

var proposeThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "task": {"type": "string", "description": "The id of a task in your list to run in the thread. Leave it out to add a new task with the title below."},
    "title": {"type": "string", "description": "For a new task: a short title the user recognizes, under 80 characters. Example: Fix login redirect"},
    "question": {"type": "string", "description": "The card's yes-or-no question, in the user's language, under 15 words, naming the work. Example: Research Reza Arap in a new thread?"},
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
    "text": {"type": "string", "description": "The note, with everything your main chat needs to act on it."}
  },
  "required": ["text"]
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
		return []mcp.Tool{
			{Name: "message_main_chat", Description: "Send a note to your main chat, where you talk with the user one to one, when it needs to know something or act: start other work, pass something on to the user, or answer you. It wakes your main chat at once. After 10 notes and answers between you without the user, ask the user instead.", InputSchema: messageMainChatSchema},
		}
	}
	return []mcp.Tool{
		{Name: "propose_thread", Description: "Ask the user whether to run a task in a new thread: a separate chat of yours where bigger work (a feature, a PR, research, a report) runs while you keep talking to the user here. Shows a card with your question and one Yes button; the task is added to your list as todo at once. Do not repeat the question in your message; call this last and end your turn.", InputSchema: proposeThreadSchema},
		{Name: "message_thread", Description: "Send the thread of one of your open tasks more work on that task or a message: something the user asked here, or an answer to its note. It reads it after its current turn. After 10 messages and notes between you without the user, ask the user instead.", InputSchema: messageThreadSchema},
		{Name: "stop_thread", Description: "Stop the current turn of a task's thread when it is going wrong. The task stays open.", InputSchema: taskIDSchema},
		{Name: "clean_up_thread", Description: "Clean up the thread of a done or dropped task once you no longer need its files: removes its git worktrees, its branches that are merged or have no new commits, and its folder. Its chat stays.", InputSchema: taskIDSchema},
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
		Task     string `json:"task"`
		Title    string `json:"title"`
		Question string `json:"question"`
		Request  string `json:"request"`
		Text     string `json:"text"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	switch name {
	case "message_main_chat":
		return box.messageMainChat(ctx, input.Text)
	}
	if box.threadID != "" {
		return "", errOnlyMainChat
	}
	switch name {
	case "propose_thread":
		return box.service.proposeThread(ctx, box.botID, threadProposal{Task: input.Task, Title: input.Title, Question: input.Question, Request: input.Request})
	case "message_thread":
		return threadMessageSent, threads.MessageFromMainChat(ctx, box.botID, input.Task, input.Text)
	case "stop_thread":
		return threadStopped, threads.StopOfBot(ctx, box.botID, input.Task)
	}
	return threadCleanedUp, threads.CleanUp(ctx, box.botID, input.Task)
}

func (box toolbox) messageMainChat(ctx context.Context, text string) (string, error) {
	sessionID, found := threadSessionOf(ctx)
	if !found {
		return "", thread.ErrNotAThread
	}
	return threadNoteSent, box.service.options.Threads.MessageFromThread(ctx, sessionID, text)
}

type threadProposal struct {
	Task     string
	Title    string
	Question string
	Request  string
}

func (service *Service) proposeThread(ctx context.Context, botID string, proposal threadProposal) (string, error) {
	question := strings.TrimSpace(proposal.Question)
	if err := checkCard(question, nil); question != "" && err != nil {
		return "", err
	}
	task, err := service.taskToPropose(ctx, botID, proposal.Task, proposal.Title)
	if err != nil {
		return "", err
	}
	if question == "" {
		question = fmt.Sprintf("Do task %s in a new thread?", task.Title)
	}
	arguments, err := json.Marshal(map[string]string{"task": task.ID, "request": proposal.Request})
	if err != nil {
		return "", err
	}
	call := &session.HeldToolCall{Tool: startTaskThreadTool, Arguments: arguments}
	if err := service.postProposal(ctx, botID, question, call); err != nil {
		return "", err
	}
	return fmt.Sprintf(threadProposed, task.ID), nil
}

func (service *Service) runApprovedStartThread(ctx context.Context, botID string, call session.HeldToolCall) string {
	var input struct {
		Task    string `json:"task"`
		Request string `json:"request"`
	}
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return "It did not run: the thread request was unreadable."
	}
	started, err := service.options.Threads.Start(ctx, thread.StartRequest{BotID: botID, TaskID: input.Task, Text: input.Request, StartedBy: startedByBot})
	if err != nil {
		return "It did not run: " + err.Error()
	}
	return fmt.Sprintf(threadStartedReply, started.TaskID, started.Title)
}
