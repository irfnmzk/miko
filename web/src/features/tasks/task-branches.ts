import type { Task, TaskWorktree } from "~/api/types";

export function taskBranches(task: Task): TaskWorktree[] {
  return task.thread?.worktrees ?? [];
}

export function branchName(branch: string): string {
  return branch.replace(/^miko\//, "");
}

export function otherBranchesText(task: Task): string {
  const others = taskBranches(task).filter((worktree) => worktree.branch !== task.branch);
  return others.length === 0 ? "" : `+${others.length}`;
}
