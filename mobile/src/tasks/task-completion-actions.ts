import type { Task } from "~/api/types";
import { TaskDone, TaskReview } from "~/api/types";

export type TaskCompletionAction = "done" | "not-done";

export function completionUndoAccessibilityLabel(task: Task): string {
  return `Undo marking ${task.title} as finished`;
}

export function taskCompletionAction(task: Task): TaskCompletionAction | null {
  if (task.state === TaskReview) return "done";
  if (task.state === TaskDone) return "not-done";
  return null;
}
