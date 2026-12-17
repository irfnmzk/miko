import type { Task } from "~/api/types";
import {
  TaskBlocked,
  TaskDone,
  TaskDropped,
  TaskNeedsYou,
  TaskReview,
  TaskWorking,
} from "~/api/types";

const dotClassNames: Record<string, string> = {
  [TaskNeedsYou]: "bg-warning ring-2 ring-warning/25",
  [TaskReview]: "bg-success ring-2 ring-success/25",
  [TaskWorking]: "bg-info",
  [TaskBlocked]: "bg-destructive",
  [TaskDone]: "bg-success",
  [TaskDropped]: "bg-muted-foreground/40",
};

export function taskStateDotClassName(task: Task): string {
  return dotClassNames[task.state] ?? "bg-muted-foreground/40";
}
