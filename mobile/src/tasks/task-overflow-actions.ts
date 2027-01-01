import type { Task } from "~/api/types";

import { taskCompletionAction } from "@/tasks/task-completion-actions";

export type TaskOverflowAction = "open-thread" | "mark-done" | "reopen";

export function taskOverflowActions(task: Task): TaskOverflowAction[] {
  const actions: TaskOverflowAction[] = [];
  if (task.thread !== undefined) actions.push("open-thread");
  const completion = taskCompletionAction(task);
  if (completion === "done") actions.push("mark-done");
  if (completion === "not-done") actions.push("reopen");
  return actions;
}
