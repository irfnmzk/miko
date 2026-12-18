import { GitBranchIcon } from "lucide-react";

import type { Task } from "~/api/types";
import { branchLabel, taskBranches } from "~/features/tasks/task-branches";
import { cn } from "~/lib/utils";

export function TaskBranchList({ task, className }: { task: Task; className?: string }) {
  const branches = taskBranches(task);
  if (branches.length === 0) return null;

  return (
    <ul className={cn("flex min-w-0 flex-col gap-0.5 text-xs text-muted-foreground", className)}>
      {branches.map((worktree) => (
        <li
          key={worktree.repo}
          className="flex min-w-0 items-center gap-1.5"
          title={`From ${worktree.base}`}
        >
          <GitBranchIcon aria-hidden className="size-3.5 shrink-0" />
          <span className="min-w-0 truncate font-mono">{branchLabel(worktree)}</span>
        </li>
      ))}
    </ul>
  );
}
