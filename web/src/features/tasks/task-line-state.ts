import type { Task } from "~/api/types";
import { TaskReview } from "~/api/types";
import { taskStateTextClassName } from "~/features/tasks/task-state-text-classes";
import { taskStateLabel } from "~/features/tasks/task-state";

export interface TaskLineState {
  label: string;
  className: string;
}

export function hasNewReplies(task: Task, seenAt: string | undefined): boolean {
  if (task.state !== TaskReview || task.thread === undefined) return false;
  const lastReply = task.thread.lastReply;
  if (lastReply === "") return false;
  return seenAt === undefined || Date.parse(lastReply) > Date.parse(seenAt);
}

export function taskLineState(task: Task, seenAt: string | undefined): TaskLineState {
  if (hasNewReplies(task, seenAt))
    return { label: "New replies", className: "text-info-foreground" };
  return { label: taskStateLabel(task), className: taskStateTextClassName(task) };
}
