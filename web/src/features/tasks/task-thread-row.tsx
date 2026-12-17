import type { Task, TaskThread } from "~/api/types";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskRowClassName } from "~/features/tasks/task-row-classes";
import { ThreadLink } from "~/features/threads/thread-link";

export function TaskThreadRow({ task, thread }: { task: Task; thread: TaskThread }) {
  return (
    <ThreadLink botId={task.botId} threadId={thread.id} fromMain className={taskRowClassName}>
      <TaskRowContent task={task} />
    </ThreadLink>
  );
}
