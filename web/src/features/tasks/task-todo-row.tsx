import type { Task } from "~/api/types";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskCardOpenClassName, taskRowClassName } from "~/features/tasks/task-row-classes";
import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";

export function TaskTodoRow({ task, wholeCard = false }: { task: Task; wholeCard?: boolean }) {
  const openDraft = useOpenTaskDraft();

  return (
    <button
      type="button"
      className={wholeCard ? taskCardOpenClassName : taskRowClassName}
      title="Start this task"
      onClick={() => openDraft(task.botId, task.id)}
    >
      <TaskRowContent task={task} />
    </button>
  );
}
