package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/thread"
)

const (
	threadStartedReply = "Started thread %s (%s). The chat already shows the user a line for it, and another when it is ready; do not announce it yourself."
	threadMessageSent  = "Sent. The thread reads it after its current turn."
	threadStopped      = "Stopped the thread's current turn. It stays open; the user can reply in it or finish it."
	threadCleanedUp    = "Removed the thread's folder. If it held git worktrees, run git worktree prune in their repositories."
	threadReadyReply   = "The user sees that this thread is ready. End your turn now; you get a message when they reply."
	threadNoteSent     = "Sent to your main chat. It reads it right away; an answer comes back here as a message."
	noThreads          = "You have no threads."
)

var (
	errThreadsUnavailable = errors.New("threads are not available")
	errOnlyMainChat       = errors.New("only your main chat starts and manages threads")
)

var startThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "title": {"type": "string", "description": "A short title the user recognizes, under 80 characters. Example: Review PR #42"},
    "request": {"type": "string", "description": "What the thread should do, written as the full request with every detail it needs: it starts without this conversation."}
  },
  "required": ["title", "request"]
}`)

var messageThreadSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "id": {"type": "string", "description": "The thread id from list_threads."},
    "text": {"type": "string", "description": "What to tell the thread."}
  },
  "required": ["id", "text"]
}`)

var messageMainChatSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "text": {"type": "string", "description": "The note, with everything your main chat needs to act on it."}
  },
  "required": ["text"]
}`)

var threadIDSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "id": {"type": "string", "description": "The thread id from list_threads."}
  },
  "required": ["id"]
}`)

var readyForReviewSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "summary": {"type": "string", "description": "A short summary for the user: what you did, links, and what is left."}
  },
  "required": ["summary"]
}`)

func (box toolbox) threadTools() []mcp.Tool {
	if box.service.options.Threads == nil {
		return nil
	}
	if box.threadID != "" {
		return []mcp.Tool{
			{Name: "ready_for_review", Description: "End your turn with this whenever nothing is left for you to do right now: the work is done, or the user needs to check it. Call it again after each reply of the user's that you finish. Shows a line in your main chat. Only the user finishes a thread; when they reply, keep working.", InputSchema: readyForReviewSchema},
			{Name: "message_main_chat", Description: "Send a note to your main chat, where you talk with the user one to one, when it needs to know something or act: start other work, pass something on to the user, or answer you. It wakes your main chat at once. After 10 notes and answers between you without the user, ask the user instead.", InputSchema: messageMainChatSchema},
		}
	}
	return []mcp.Tool{
		{Name: "start_thread", Description: "Start a thread: a separate chat next to this one where you work on one bigger piece of work (a PR, research, a report) while you keep talking to the user here. Use it for work that takes long or needs several rounds with the user. The user may be asked first.", InputSchema: startThreadSchema},
		{Name: "list_threads", Description: "List your threads with their state.", InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`)},
		{Name: "message_thread", Description: "Send one of your open threads a message, for example something the user asked here or an answer to its note. It reads it after its current turn. After 10 messages and notes between you without the user, ask the user instead.", InputSchema: messageThreadSchema},
		{Name: "stop_thread", Description: "Stop a thread's current turn when it is going wrong. The thread stays open.", InputSchema: threadIDSchema},
		{Name: "clean_up_thread", Description: "Delete the folder of a thread the user finished, once you no longer need its files. Its chat stays.", InputSchema: threadIDSchema},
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
		ID      string `json:"id"`
		Title   string `json:"title"`
		Request string `json:"request"`
		Text    string `json:"text"`
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	if name == "ready_for_review" {
		return box.readyForReview(ctx, input.Summary)
	}
	if name == "message_main_chat" {
		return box.messageMainChat(ctx, input.Text)
	}
	if box.threadID != "" {
		return "", errOnlyMainChat
	}
	switch name {
	case "start_thread":
		return box.service.startThread(ctx, box.botID, input.Title, input.Request)
	case "list_threads":
		return orNoThreads(threads.Overview(ctx, box.botID)), nil
	case "message_thread":
		return threadMessageSent, threads.MessageFromMainChat(ctx, box.botID, input.ID, input.Text)
	case "stop_thread":
		return threadStopped, threads.StopOfBot(ctx, box.botID, input.ID)
	}
	return threadCleanedUp, threads.CleanUp(ctx, box.botID, input.ID)
}

func (box toolbox) readyForReview(ctx context.Context, summary string) (string, error) {
	sessionID, found := threadSessionOf(ctx)
	if !found {
		return "", thread.ErrNotAThread
	}
	_, err := box.service.options.Threads.MarkReady(ctx, sessionID, summary)
	return threadReadyReply, err
}

func (box toolbox) messageMainChat(ctx context.Context, text string) (string, error) {
	sessionID, found := threadSessionOf(ctx)
	if !found {
		return "", thread.ErrNotAThread
	}
	return threadNoteSent, box.service.options.Threads.MessageFromThread(ctx, sessionID, text)
}

func orNoThreads(overview string) string {
	if overview == "" {
		return noThreads
	}
	return overview
}

func (service *Service) startThread(ctx context.Context, botID string, title string, request string) (string, error) {
	if !service.options.Threads.Settings(ctx, botID).AskFirst {
		return service.runStartThread(ctx, botID, title, request)
	}
	arguments, err := json.Marshal(map[string]string{"title": title, "request": request})
	if err != nil {
		return "", err
	}
	call := &session.HeldToolCall{Tool: "start_thread", Arguments: arguments}
	return cardEndTurn, service.postToolApproval(ctx, botID, "Start thread: "+title, call)
}

func (service *Service) runStartThread(ctx context.Context, botID string, title string, request string) (string, error) {
	started, err := service.options.Threads.Start(ctx, thread.StartRequest{BotID: botID, Title: title, Text: request, StartedBy: startedByBot})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(threadStartedReply, started.Title, started.ID), nil
}

func (service *Service) runApprovedStartThread(ctx context.Context, botID string, call session.HeldToolCall) string {
	var input struct {
		Title   string `json:"title"`
		Request string `json:"request"`
	}
	if err := json.Unmarshal(call.Arguments, &input); err != nil {
		return "It did not run: the thread request was unreadable."
	}
	reply, err := service.runStartThread(ctx, botID, input.Title, input.Request)
	if err != nil {
		return "It did not run: " + err.Error()
	}
	return reply
}
