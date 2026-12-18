import type { TaskGroup } from "~/features/tasks/task-groups";
import { TaskPagePreview } from "~/features/tasks/task-page-preview";
import { taskPreview } from "~/features/tasks/task-previews";
import { TaskRow } from "~/features/tasks/task-row";

export function TaskGroupList({ group }: { group: TaskGroup }) {
  return (
    <section aria-label={group.label} className="flex flex-col gap-1">
      <h3 className="flex items-center gap-1.5 px-2 text-label text-muted-foreground">
        {group.label}
        <span className="tabular-nums">· {group.tasks.length}</span>
      </h3>
      <ul className="flex flex-col">
        {group.tasks.map((task) => {
          const preview = taskPreview(task);
          return (
            <TaskRow
              key={task.id}
              task={task}
              preview={
                preview === null ? undefined : (
                  <TaskPagePreview preview={preview} version={task.updatedAt} />
                )
              }
            />
          );
        })}
      </ul>
    </section>
  );
}
