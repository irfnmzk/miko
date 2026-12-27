import type { Task } from "~/api/types";
import { TaskDone } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

export type TaskCompletionAction = "done" | "not-done";

export function completionUndoAccessibilityLabel(task: Task): string {
  return `Undo marking ${task.title} as done`;
}

export function taskCompletionAction(task: Task): TaskCompletionAction | null {
  if (task.state === TaskDone) return "not-done";
  if (isSettledTask(task)) return null;
  return "done";
}
