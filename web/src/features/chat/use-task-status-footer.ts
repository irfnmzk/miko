import type { ThreadMention } from "~/api/types";
import { TaskBlocked } from "~/api/types";
import { taskLineState } from "~/features/tasks/task-line-state";
import { taskStateDotClassName } from "~/features/tasks/task-state-dot-classes";
import { useTaskOfThread } from "~/features/tasks/use-task-of-thread";
import { useTaskSeenStore } from "~/state/task-seen-store";

function firstLine(text: string): string {
  return (
    text
      .split("\n")
      .find((line) => line.trim() !== "")
      ?.trim() ?? ""
  );
}

export function useTaskStatusFooter(thread: ThreadMention) {
  const task = useTaskOfThread(thread.id);
  const seenAt = useTaskSeenStore((state) => state.seen[thread.id]);
  if (task === null) return null;
  const state = taskLineState(task, seenAt);
  return {
    label: state.label,
    stateClassName: state.className,
    dotClassName: taskStateDotClassName(task),
    detail: firstLine(task.state === TaskBlocked ? task.notes : task.summary),
  };
}
