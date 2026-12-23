import type { Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";

const stateTextClasses: Record<string, string> = {
  [TaskNeedsYou]: "text-status-needs",
  [TaskReview]: "text-status-ready",
};

export function stateTextClass(task: Task): string {
  return stateTextClasses[task.state] ?? "text-muted-foreground";
}
