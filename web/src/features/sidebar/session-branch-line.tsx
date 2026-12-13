import { FolderGit2Icon } from "lucide-react";
import type { ReactNode } from "react";

export function SessionBranchLine({
  branch,
  worktreePath,
  children,
}: {
  branch: string;
  worktreePath: string;
  children: ReactNode;
}) {
  return (
    <div className="mt-0.5 -mr-0.75 flex min-h-4 min-w-0 items-center gap-1.5 overflow-x-clip pr-0.75 text-xs text-secondary-label">
      <span className="flex min-w-0 max-w-max basis-0 grow-[100] items-center gap-1.5 text-xs text-secondary-label">
        <span
          role="img"
          aria-label={`Worktree: ${worktreePath} (${branch})`}
          title={`Worktree: ${worktreePath} (${branch})`}
          className="inline-flex items-center justify-center"
        >
          <FolderGit2Icon className="size-3.5 shrink-0 text-icon-muted" />
        </span>
        <span className="flex min-w-0">
          <span className="inline-flex min-w-0 max-w-full overflow-hidden whitespace-nowrap">
            <span className="min-w-0 truncate">{branch}</span>
          </span>
        </span>
      </span>
      <span className="-ml-1.5 min-w-0 flex-1" />
      {children}
    </div>
  );
}
