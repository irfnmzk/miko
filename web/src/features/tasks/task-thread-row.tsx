import type { Task, TaskThread } from "~/api/types";
import { TaskRowContent } from "~/features/tasks/task-row-content";
import { taskCardOpenClassName, taskRowClassName } from "~/features/tasks/task-row-classes";
import { ThreadLink } from "~/features/threads/thread-link";

export function TaskThreadRow({
  task,
  thread,
  taker = "",
  wholeCard = false,
}: {
  task: Task;
  thread: TaskThread;
  taker?: string;
  wholeCard?: boolean;
}) {
  return (
    <ThreadLink
      botId={task.botId}
      threadId={thread.id}
      fromMain
      className={wholeCard ? taskCardOpenClassName : taskRowClassName}
    >
      <TaskRowContent task={task} taker={taker} />
    </ThreadLink>
  );
}
