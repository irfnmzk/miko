import { ChevronDownIcon } from "lucide-react";
import { useState } from "react";

import type { Task } from "~/api/types";
import { TaskListRowDetails } from "~/features/tasks/task-list-row-details";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskRowClassName, taskRowItemClassName } from "~/features/tasks/task-row-classes";
import { TaskRowMenu } from "~/features/tasks/task-row-menu";
import { cn } from "~/lib/utils";

export function TaskListRow({ task }: { task: Task }) {
  const [expanded, setExpanded] = useState(false);

  return (
    <li className="flex min-w-0 flex-col">
      <div className={taskRowItemClassName}>
        <button
          type="button"
          aria-expanded={expanded}
          className={taskRowClassName}
          onClick={() => setExpanded(!expanded)}
        >
          <ChevronDownIcon
            aria-hidden
            className={cn(
              "size-3.5 shrink-0 text-muted-foreground transition-transform",
              !expanded && "-rotate-90",
            )}
          />
          <TaskRowContent task={task} />
        </button>
        <TaskRowMenu task={task} />
      </div>
      {expanded ? <TaskListRowDetails task={task} /> : null}
    </li>
  );
}
