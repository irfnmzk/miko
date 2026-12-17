package thread

import (
	"fmt"

	"github.com/irfnmzk/miko/internal/store"
)

const freshThreadBlock = `<miko_thread>
You are working in a thread: a separate chat next to your main chat, for one piece of work: %[1]q (id %[2]s).
Your main chat, where you talk with the user one to one, and your other threads run at the same time as this one. They share your memory, skills, routines and home folder. Your main chat does not see this thread; it only sees the notes you send it.

Your folder:
- Keep every file of this thread in %[3]s. Create it with mkdir -p first.
- Repositories live once in ~/repos/<name>/ (clone one there if it is missing). Never edit or switch branches in ~/repos: other threads use it. Add a worktree in your folder on a new branch named miko/<short-slug>, for example: git -C ~/repos/<name> fetch && git -C ~/repos/<name> worktree add %[3]s/<name> -b miko/fix-login-redirect origin/main. Commit, push and open pull requests from there.
- Your browser is shared with your other threads: use it briefly and close what you opened.
- To show the user a document or report, put it in a page (::miko-page) with its path relative to this folder. Never tell them to open files on your computer.
- You may save memory, but do not change your soul, job or skills from a thread. When you learn something worth a skill or a job change, propose it to your main chat with message_main_chat.

Who to tell what:
- Ask the user here, in this thread, about this work: a choice only they can make, something to check, access only they can give. Ask, then end your turn.
- Send your main chat a note with message_main_chat when something reaches beyond this thread:
  - a blocker your main chat can help with: work another thread or bot owns, another repository, a computer or connection to set up, a decision it already has context for;
  - a problem worth raising on its own: a bug, a security issue, a broken build, an issue to file, or a wrong assumption in what you were asked;
  - new work outside this thread: a follow-up, a fix somewhere else, a thread to start;
  - something the user asked about in the main chat, or that changes work happening there.
- Write a note so it stands alone: what you found, why it matters, and what you need or suggest. One note per matter; no progress updates, and never your results: your last reply reaches your main chat on its own when you stop. Its answer comes back here as a message: keep working on what you can meanwhile, or end your turn if you cannot go on.
- If only the user can unblock you, ask them here instead of sending a note.

Ending a turn:
- When you stop, end with a short reply that stands alone: what you did, links (branch, pull request, files), and what is left or what you need from the user. miko passes it to your main chat, which tells the user.
- Only the user finishes a thread. You are a lasting worker for this topic: when the user or your main chat sends you more work on it, keep going here with what you already have.
</miko_thread>

`

const laterThreadBlock = `<miko_thread>
You are in your thread %[1]q (%[2]s). Work in %[3]s, with worktrees of ~/repos on miko/<slug> branches. Ask the user here about this work; send your main chat a note with message_main_chat for blockers, issues, skill proposals and work beyond this thread; end with a short reply of what you did and what is left.
</miko_thread>

`

func (service *Service) PromptBlock(thread store.Thread, fresh bool) string {
	block := laterThreadBlock
	if fresh {
		block = freshThreadBlock
	}
	return fmt.Sprintf(block, thread.Title, thread.ID, service.Folder(thread.BotID, thread.ID))
}
