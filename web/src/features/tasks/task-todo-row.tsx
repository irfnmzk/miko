import type { Task } from "~/api/types";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskRowClassName } from "~/features/tasks/task-row-classes";
import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";

export function TaskTodoRow({ task }: { task: Task }) {
  const openDraft = useOpenTaskDraft();

  return (
    <button
      type="button"
      className={taskRowClassName}
      title="Work on this task in a thread"
      onClick={() => openDraft(task.botId, task.id)}
    >
      <TaskRowContent task={task} />
    </button>
  );
}
