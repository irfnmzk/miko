package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/mcp"
	"github.com/irfnmzk/miko/internal/worktree"
)

const (
	openWorktreeDescription  = "Get a git worktree to change a repository in. The first time, miko clones the repository into ~/repos, which only miko changes; then it fetches and makes a worktree on a new miko/<slug> branch from the repository's default branch. Work, commit, push and open pull requests in the path it returns, never in ~/repos. Asking again for the same repository in this chat gives the same worktree. For a private repository, sign in to GitHub first (gh auth login, or use_secret with a GH_TOKEN)."
	closeWorktreeDescription = "Remove one of this chat's worktrees once its work is pushed or not needed. Its branch is deleted when it is merged or fully pushed, and kept otherwise. Refuses while the worktree has uncommitted changes."
	worktreeOpened           = "Opened a worktree of %s at %s on branch %s, from %s. Work, commit and push there."
	worktreeAlreadyOpen      = "This chat already has a worktree of %s at %s on branch %s, from %s. Keep working there."
	worktreeClosed           = "Removed the worktree of %s and deleted its branch %s."
	worktreeClosedKept       = "Removed the worktree of %s. Its branch %s has commits that are not merged or pushed, so it stays in repos/%s.git in your home folder."
)

var errWorktreesUnavailable = errors.New("worktrees are not available")

var openWorktreeSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "repo": {"type": "string", "description": "The repository: owner/name for GitHub, or its clone URL."},
    "slug": {"type": "string", "description": "A few words for the change, used as the branch name miko/<slug>. Example: fix-login-redirect"}
  },
  "required": ["repo", "slug"]
}`)

var closeWorktreeSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "repo": {"type": "string", "description": "The repository whose worktree to remove: owner/name, its clone URL or its name."}
  },
  "required": ["repo"]
}`)

func worktreeTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "open_worktree", Description: openWorktreeDescription, InputSchema: openWorktreeSchema},
		{Name: "close_worktree", Description: closeWorktreeDescription, InputSchema: closeWorktreeSchema},
	}
}

func (box toolbox) callWorktreeTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	worktrees := box.service.options.Worktrees
	if worktrees == nil {
		return "", errWorktreesUnavailable
	}
	var input struct {
		Repo string `json:"repo"`
		Slug string `json:"slug"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object")
	}
	owner, err := box.worktreeOwner(ctx)
	if err != nil {
		return "", err
	}
	if name == "close_worktree" {
		return box.closeWorktree(ctx, worktrees, owner, input.Repo)
	}
	return box.openWorktree(ctx, worktrees, owner, input.Repo, input.Slug)
}

func (box toolbox) openWorktree(ctx context.Context, worktrees *worktree.Service, owner string, repo string, slug string) (string, error) {
	opened, created, err := worktrees.Open(ctx, box.botID, owner, repo, slug)
	if err != nil {
		return "", err
	}
	if created {
		box.service.publishTasks(ctx, box.botID)
		return fmt.Sprintf(worktreeOpened, opened.Repo, opened.Path, opened.Branch, opened.Base), nil
	}
	return fmt.Sprintf(worktreeAlreadyOpen, opened.Repo, opened.Path, opened.Branch, opened.Base), nil
}

func (box toolbox) closeWorktree(ctx context.Context, worktrees *worktree.Service, owner string, repo string) (string, error) {
	closed, err := worktrees.Close(ctx, box.botID, owner, repo)
	if err != nil {
		return "", err
	}
	box.service.publishTasks(ctx, box.botID)
	return closedText(closed), nil
}

func closedText(closed worktree.Closed) string {
	if closed.BranchDeleted {
		return fmt.Sprintf(worktreeClosed, closed.Worktree.Repo, closed.Worktree.Branch)
	}
	return fmt.Sprintf(worktreeClosedKept, closed.Worktree.Repo, closed.Worktree.Branch, closed.Worktree.Repo)
}

func (box toolbox) worktreeOwner(ctx context.Context) (string, error) {
	if box.threadID != "" {
		record, err := box.service.options.Store.Thread(ctx, box.threadID)
		if err != nil {
			return "", fmt.Errorf("find this thread: %w", err)
		}
		return record.TaskID, nil
	}
	if box.runSessionID != "" {
		return runOwner(box.runSessionID), nil
	}
	return worktree.MainChat, nil
}

func runOwner(sessionID string) string {
	if len(sessionID) > 8 {
		sessionID = sessionID[:8]
	}
	return "run-" + sessionID
}
