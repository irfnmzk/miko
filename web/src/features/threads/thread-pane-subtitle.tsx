import { ChevronDownIcon } from "lucide-react";

import type { Bot, Task } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { TaskGroupLabel } from "~/features/groups/task-group-label";
import { TaskBranchMenu } from "~/features/tasks/task-branch-menu";
import { TaskStateIcon } from "~/features/tasks/task-state-icon";
import { taskStateLabel } from "~/features/tasks/task-state";
import { cn } from "~/lib/utils";

export function ThreadPaneSubtitle({
  bot,
  task,
  notesOpen,
  onToggleNotes,
  className,
}: {
  bot?: Bot;
  task: Task;
  notesOpen?: boolean;
  onToggleNotes?: () => void;
  className?: string;
}) {
  const hasBranches = task.branch !== "";

  return (
    <div
      className={cn("flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground", className)}
    >
      <TaskStateIcon task={task} labelled={false} className="h-4 w-[1.33rem]" />
      <span className="shrink-0 text-foreground">{taskStateLabel(task)}</span>
      {hasBranches ? (
        <>
          <span aria-hidden>·</span>
          <TaskBranchMenu task={task} />
        </>
      ) : null}
      {bot ? (
        <>
          <span aria-hidden>·</span>
          <span title={bot.name} className="flex min-w-0 items-center gap-1">
            <BotAvatar bot={bot} className="size-4 shrink-0" />
            {hasBranches ? null : <span className="min-w-0 truncate">{bot.name}</span>}
          </span>
        </>
      ) : null}
      {onToggleNotes ? (
        <button
          type="button"
          aria-expanded={notesOpen}
          aria-label={notesOpen ? "Hide notes" : "Show notes"}
          title={notesOpen ? "Hide notes" : "Show notes"}
          onClick={onToggleNotes}
          className="-my-1 flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-md outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ChevronDownIcon
            aria-hidden
            className={cn("size-3.5 transition-transform", notesOpen && "rotate-180")}
          />
        </button>
      ) : null}
      <TaskGroupLabel task={task} />
    </div>
  );
}
