import type { ReactNode } from "react";

import type { Task } from "~/api/types";
import { TaskNotesRow } from "~/features/tasks/task-notes-row";
import { TaskRowMenu } from "~/features/tasks/task-row-menu";
import { taskCardClassName, taskCardLineClassName } from "~/features/tasks/task-row-classes";
import { TaskThreadRow } from "~/features/tasks/task-thread-row";
import { TaskTodoRow } from "~/features/tasks/task-todo-row";
import { opensThreadOnClick } from "~/features/tasks/task-state";

function TaskRowBody({ task }: { task: Task }) {
  if (task.thread !== undefined)
    return <TaskThreadRow task={task} thread={task.thread} wholeCard />;
  if (opensThreadOnClick(task)) return <TaskTodoRow task={task} wholeCard />;
  return <TaskNotesRow task={task} wholeCard />;
}

export function TaskRow({ task, preview }: { task: Task; preview?: ReactNode }) {
  return (
    <li className={taskCardClassName}>
      <div className={taskCardLineClassName}>
        <TaskRowBody task={task} />
        <div className="relative z-10">
          <TaskRowMenu task={task} />
        </div>
      </div>
      {preview}
    </li>
  );
}
