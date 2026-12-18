import type { Task } from "~/api/types";
import { TaskBlocked, TaskNeedsYou, TaskReview, TaskWorking } from "~/api/types";

const textClassNames: Record<string, string> = {
  [TaskNeedsYou]: "text-warning-foreground",
  [TaskReview]: "text-success-foreground",
  [TaskWorking]: "text-info-foreground",
  [TaskBlocked]: "text-destructive-foreground",
};

export function taskStateTextClassName(task: Task): string {
  return textClassNames[task.state] ?? "text-muted-foreground";
}
