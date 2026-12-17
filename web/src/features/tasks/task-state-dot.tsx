import type { Task } from "~/api/types";
import { taskStateDotClassName } from "~/features/tasks/task-state-dot-classes";
import { taskStateLabel } from "~/features/tasks/task-state";
import { cn } from "~/lib/utils";

export function TaskStateDot({ task, labelled = true }: { task: Task; labelled?: boolean }) {
  const label = taskStateLabel(task);
  return (
    <span
      role={labelled ? "img" : undefined}
      aria-label={labelled ? label : undefined}
      aria-hidden={labelled ? undefined : true}
      title={labelled ? label : undefined}
      className={cn("size-2 shrink-0 rounded-full", taskStateDotClassName(task))}
    />
  );
}
