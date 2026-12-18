import type { Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";

const textClassNames: Record<string, string> = {
  [TaskNeedsYou]: "text-(--status-needs)",
  [TaskReview]: "text-(--status-ready)",
};

export function taskStateTextClassName(task: Task): string {
  return textClassNames[task.state] ?? "text-muted-foreground";
}
