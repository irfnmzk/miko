import type { Task, TaskWorktree } from "~/api/types";

export function taskBranches(task: Task): TaskWorktree[] {
  return task.thread?.worktrees ?? [];
}

export function branchLabel(worktree: TaskWorktree): string {
  return `${worktree.repo} · ${worktree.branch}`;
}
