import type { Task } from "~/api/types";
import { TaskNotesRow } from "~/features/tasks/task-notes-row";
import { TaskRowMenu } from "~/features/tasks/task-row-menu";
import { taskRowItemClassName } from "~/features/tasks/task-row-classes";
import { TaskThreadRow } from "~/features/tasks/task-thread-row";
import { TaskTodoRow } from "~/features/tasks/task-todo-row";
import { opensThreadOnClick } from "~/features/tasks/task-state";

function TaskRowBody({ task }: { task: Task }) {
  if (task.thread !== undefined) return <TaskThreadRow task={task} thread={task.thread} />;
  if (opensThreadOnClick(task)) return <TaskTodoRow task={task} />;
  return <TaskNotesRow task={task} />;
}

export function TaskRow({ task }: { task: Task }) {
  return (
    <li className={taskRowItemClassName}>
      <TaskRowBody task={task} />
      <TaskRowMenu task={task} />
    </li>
  );
}
