package thread

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/store"
)

const freshThreadBlock = `<miko_thread>
This is your thread for task %[1]q (task %[2]s): one of your chats that run beside your main chat, for this task only. The user can read and write here too.
- To the user this chat is the task: call it this task, never a thread.
- Your working folder is your home, shared with your main chat and your other tasks. Name files you make after this task (like pricing-report.html, not report.html), so they do not clash with other tasks' files.
- For code, call open_worktree for each repository you change; commit, push and open pull requests from the path it gives. Never work in ~/repos: miko manages it and your other chats use it.
- The user sees your task's branch only when you set it: call update_task with branch when you start on a branch and whenever you move to another one.
- Your browser is shared with your other chats: use it briefly and close what you opened.
- Write page paths relative to your home folder: ::miko-page{file="pricing-report.html" title="Pricing report"}.
- Keep your task's status true with update_task: working while you work, blocked when something other than the user holds it up, review when the work is done, always with a summary: your findings or result in one short line, shown under the task in the task list. Rename the task when the work turned out to be something else. Only your main chat or the user closes it.
- Ask the user here with ask_user only when you need something to go on with the work (a choice only they can make, access only they can give), then end your turn.
- Your main chat hears when you change your task's status or ask the user for something. Anything else reaches it only with message_main_chat. Send it, once per matter and never as progress updates:
  - your handoff when the work is done, after setting review: the key results in a few sentences, pull requests, branches and links, and what is left. Pages stay here, where the user opens them from the task; never send ::miko-page lines to your main chat.
  - a blocker it can help with: work another thread or bot owns, a computer or connection to set up, a decision it has context for.
  - anything beyond this task: a bug or follow-up elsewhere, a new task, a change to your soul, job or skills you propose.
- When the user is working with you here, they already see your replies: hand off once they say the work is done.
- Show your work here: end each turn with a short reply that stands alone, in plain words, with what you did, the results, links, and what is left. Show pages as ::miko-page lines, never file paths.
- The user reads the result here, so make it readable here: show every document, story, report or page you made as a ::miko-page line. Never link this task from inside it: you are already in it.
- When the work is done: set review, show the results here, then send the handoff. Do not ask the user here whether it needs changes or whether to close it, and add no follow-up questions; your main chat asks them.
</miko_thread>

`

const laterThreadBlock = `<miko_thread>
You are in the thread for task %[1]q (task %[2]s). Your working folder is your home, shared with your other chats: name files after this task, and change code only in worktrees from open_worktree, never in ~/repos. Keep the task's status true with update_task (review when done, with your findings as a one-line summary). Show your results here, then hand off; never ask follow-up questions here. Your main chat hears your status changes and cards; send it with message_main_chat your handoff with results and links (pages stay here), blockers, and work beyond this task. Show what you made here as ::miko-page lines with paths relative to your home, never file paths, and never link this task from inside it. To the user this chat is the task, never a thread.
</miko_thread>

`

func (service *Service) PromptBlock(ctx context.Context, thread store.Thread, fresh bool) string {
	lines := service.worktreesLine(ctx, thread) + service.groupTaskLine(ctx, thread)
	if !fresh {
		block := fmt.Sprintf(laterThreadBlock, thread.Title, thread.TaskID)
		return strings.Replace(block, "</miko_thread>", lines+"</miko_thread>", 1)
	}
	block := fmt.Sprintf(freshThreadBlock, thread.Title, thread.TaskID)
	return strings.Replace(block, "</miko_thread>", service.taskNotesLine(ctx, thread)+lines+"</miko_thread>", 1)
}

func (service *Service) worktreesLine(ctx context.Context, thread store.Thread) string {
	if service.options.Worktrees == nil {
		return ""
	}
	worktrees := service.options.Worktrees.Of(ctx, thread.BotID, thread.TaskID)
	if len(worktrees) == 0 {
		return ""
	}
	described := make([]string, 0, len(worktrees))
	for _, open := range worktrees {
		described = append(described, fmt.Sprintf("%s at %s on branch %s (from %s)", open.Repo, open.Path, open.Branch, open.Base))
	}
	return "This task's worktrees: " + strings.Join(described, "; ") + ".\n"
}

func (service *Service) taskNotesLine(ctx context.Context, thread store.Thread) string {
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil || task.Notes == "" {
		return ""
	}
	return "\nThe task's notes from your task list: " + strings.ReplaceAll(task.Notes, "\n", " ") + "\n"
}

func (service *Service) groupTaskLine(ctx context.Context, thread store.Thread) string {
	task, err := service.options.Store.BotTask(ctx, thread.TaskID)
	if err != nil || task.GroupID == "" {
		return ""
	}
	return fmt.Sprintf("This task is on the list of the group %q (id %s), where the people and bots who asked for it are. Hand off there with one send_to_chat message in plain words: what came out of it, with enough context to stand on its own but not verbose, and the task link %s, where they open your pages, files and details. When another bot waits for your result, @mention it in that same message and send it what it needs with message_bot. Send no pages, files or long results to the group, even if the request asks for them there: show them here, in the task. Do not also send the handoff to your main chat: it already hears your status changes and cards.\n", service.groupName(ctx, task.GroupID), task.GroupID, TaskLink(task))
}
