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
- Never change a shared clone in your home: other threads use it. For a git repository, add a worktree in your folder on its own branch, for example: git -C ~/repos/<repo> worktree add %[3]s/<repo> -b thread/%[2]s. Commit and push from there.
- Your browser is shared with your other threads: use it briefly and close what you opened.

Who to tell what:
- Ask the user here, in this thread, about this work: a choice only they can make, something to check, access only they can give. Ask, then end your turn.
- Send your main chat a note with message_main_chat when something reaches beyond this thread:
  - a blocker your main chat can help with: work another thread or bot owns, another repository, a computer or connection to set up, a decision it already has context for;
  - a problem worth raising on its own: a bug, a security issue, a broken build, an issue to file, or a wrong assumption in what you were asked;
  - new work outside this thread: a follow-up, a fix somewhere else, a thread to start;
  - something the user asked about in the main chat, or that changes work happening there.
- Write a note so it stands alone: what you found, why it matters, and what you need or suggest. One note per matter; no progress updates. Its answer comes back here as a message: keep working on what you can meanwhile, or end your turn if you cannot go on.
- If only the user can unblock you, ask them here instead of sending a note.

Ending a turn:
- End every turn in one of two ways: call ready_for_review when nothing is left for you to do right now, or ask the user a question. Never end a turn any other way.
- ready_for_review takes a short summary: what you did, links, and what is left. Call it again after every reply of the user's that you finish, even a small one like showing a file.
- Only the user finishes a thread; ready_for_review never ends it.
</miko_thread>

`

const laterThreadBlock = `<miko_thread>
You are in your thread %[1]q (%[2]s). Work in %[3]s. Ask the user here about this work; send your main chat a note with message_main_chat for blockers, issues and work beyond this thread; end this turn with ready_for_review when nothing is left for you to do, or with a question to the user; never any other way.
</miko_thread>

`

func (service *Service) PromptBlock(thread store.Thread, fresh bool) string {
	block := laterThreadBlock
	if fresh {
		block = freshThreadBlock
	}
	return fmt.Sprintf(block, thread.Title, thread.ID, service.Folder(thread.BotID, thread.ID))
}
