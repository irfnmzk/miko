import type { Item, Task } from "~/api/types";
import { TaskBrief } from "~/features/tasks/task-brief";
import { taskBriefShown } from "~/features/tasks/task-brief-shown";
import { ThreadStartHint } from "~/features/threads/thread-start-hint";

export function threadLeading(task: Task, items: readonly Item[], inPane: boolean) {
  const waiting = items.length === 0;
  if (inPane) return waiting ? <ThreadStartHint /> : undefined;
  if (!taskBriefShown(items)) return undefined;
  return <TaskBrief task={task} waiting={waiting} />;
}
