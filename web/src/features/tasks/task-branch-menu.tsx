import { Menu as MenuPrimitive } from "@base-ui/react/menu";
import { GitBranchIcon } from "lucide-react";

import type { Task } from "~/api/types";
import { MenuItem } from "~/components/ui/menu-item";
import { MenuPopup } from "~/components/ui/menu-popup";
import { branchName, otherBranchesText, taskBranches } from "~/features/tasks/task-branches";

const branchTriggerClassName =
  "-mx-1 flex min-w-0 cursor-pointer items-center gap-1 rounded-md px-1 py-0.5 outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-popup-open:bg-accent data-popup-open:text-foreground [-webkit-app-region:no-drag]";

export function TaskBranchMenu({ task }: { task: Task }) {
  const worktrees = taskBranches(task);
  const others = otherBranchesText(task);

  return (
    <MenuPrimitive.Root modal={false}>
      <MenuPrimitive.Trigger
        aria-label={`Branch: ${task.branch}`}
        className={branchTriggerClassName}
      >
        <GitBranchIcon aria-hidden className="size-3 shrink-0" />
        <span className="min-w-0 truncate">{branchName(task.branch)}</span>
        {others === "" ? null : <span className="shrink-0">{others}</span>}
      </MenuPrimitive.Trigger>
      <MenuPopup align="end" className="max-h-72 max-w-80 overflow-y-auto">
        <p className="px-2 py-1.5 text-xs text-muted-foreground">Click a branch to copy it</p>
        <MenuItem onClick={() => void navigator.clipboard.writeText(task.branch)}>
          <span className="flex min-w-0 flex-col">
            <span className="truncate text-sm">{task.branch}</span>
            <span className="truncate text-xs text-muted-foreground">working on it now</span>
          </span>
        </MenuItem>
        {worktrees
          .filter((worktree) => worktree.branch !== task.branch)
          .map((worktree) => (
            <MenuItem
              key={worktree.repo}
              onClick={() => void navigator.clipboard.writeText(worktree.branch)}
            >
              <span className="flex min-w-0 flex-col">
                <span className="truncate text-sm">{worktree.branch}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {worktree.repo} · from {worktree.base}
                </span>
              </span>
            </MenuItem>
          ))}
      </MenuPopup>
    </MenuPrimitive.Root>
  );
}
