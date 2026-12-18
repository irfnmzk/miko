import type { Task } from "~/api/types";
import { taskDetailLine } from "~/features/tasks/task-groups";
import { TaskStateIcon } from "~/features/tasks/task-state-icon";
import { taskStateTextClassName } from "~/features/tasks/task-state-text-classes";
import { taskStateLabel } from "~/features/tasks/task-state";
import { shortAgo } from "~/lib/short-ago";
import { useNow } from "~/lib/use-now";
import { cn } from "~/lib/utils";

export function TaskRowContent({ task, taker = "" }: { task: Task; taker?: string }) {
  const now = useNow(60_000);
  const detail = taskDetailLine(task);

  return (
    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
      <span className="flex min-w-0 items-baseline gap-2">
        <span className="min-w-0 flex-1 truncate text-sm text-foreground" dir="auto">
          {task.title}
        </span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
          {shortAgo(task.updatedAt, now)}
        </span>
      </span>
      <span className="flex min-w-0 items-center gap-1.5 text-xs">
        <TaskStateIcon task={task} labelled={false} />
        <span className={cn("shrink-0", taskStateTextClassName(task))}>{taskStateLabel(task)}</span>
        {taker === "" ? null : (
          <span className="max-w-[40%] shrink-0 truncate text-muted-foreground">· {taker}</span>
        )}
        {detail === "" ? null : (
          <span className="min-w-0 truncate text-muted-foreground" dir="auto">
            · {detail}
          </span>
        )}
      </span>
    </span>
  );
}
