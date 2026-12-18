import type { Bot, Task } from "~/api/types";
import { GroupTaskRowMenu } from "~/features/tasks/group-task-row-menu";
import { TaskNotesRow } from "~/features/tasks/task-notes-row";
import { taskRowItemClassName } from "~/features/tasks/task-row-classes";
import { TaskThreadRow } from "~/features/tasks/task-thread-row";

export function GroupTaskRow({ task, members }: { task: Task; members: readonly Bot[] }) {
  const taker = members.find((member) => member.id === task.botId)?.name ?? "";
  return (
    <li className={taskRowItemClassName}>
      {task.thread === undefined ? (
        <TaskNotesRow task={task} taker={taker} />
      ) : (
        <TaskThreadRow task={task} thread={task.thread} taker={taker} />
      )}
      <GroupTaskRowMenu task={task} members={members} />
    </li>
  );
}
