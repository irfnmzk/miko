import { MessagesSquareIcon } from "lucide-react";

import type { Task } from "~/api/types";
import { TaskStateDot } from "~/features/tasks/task-state-dot";
import { taskStateLabel } from "~/features/tasks/task-state";

export function TaskRowContent({ task, taker = "" }: { task: Task; taker?: string }) {
  return (
    <>
      <span className="min-w-0 flex-1 truncate text-sm text-foreground" dir="auto">
        {task.title}
      </span>
      {taker === "" ? null : (
        <span className="max-w-[30%] shrink-0 truncate text-xs text-muted-foreground">{taker}</span>
      )}
      {task.thread === undefined ? null : (
        <MessagesSquareIcon
          role="img"
          aria-label="Has a chat"
          className="size-3.5 shrink-0 text-muted-foreground"
        />
      )}
      <span className="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground">
        <TaskStateDot task={task} labelled={false} />
        {taskStateLabel(task)}
      </span>
    </>
  );
}
