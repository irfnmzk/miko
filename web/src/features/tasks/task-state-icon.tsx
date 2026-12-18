import type { Task } from "~/api/types";
import { StatusSlime } from "~/features/tasks/status-slime";
import { statusLookOf } from "~/features/tasks/status-look";
import { taskStateLabel } from "~/features/tasks/task-state";

export function TaskStateIcon({
  task,
  labelled = true,
  className,
}: {
  task: Task;
  labelled?: boolean;
  className?: string;
}) {
  const label = taskStateLabel(task);
  return (
    <span
      role={labelled ? "img" : undefined}
      aria-label={labelled ? label : undefined}
      aria-hidden={labelled ? undefined : true}
      title={labelled ? label : undefined}
      className="flex shrink-0"
    >
      <StatusSlime look={statusLookOf(task)} className={className} />
    </span>
  );
}
