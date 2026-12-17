import type { Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";
import { containsAll, searchWords } from "~/lib/search";
import { isSettledTask, openTasks } from "~/features/tasks/task-state";

export type TaskFilter = "open" | "needs_you" | "review" | "closed" | "all";

export const taskFilters: { value: TaskFilter; label: string }[] = [
  { value: "open", label: "Open" },
  { value: "needs_you", label: "Needs you" },
  { value: "review", label: "Ready" },
  { value: "closed", label: "Closed" },
  { value: "all", label: "All" },
];

export const tasksShownInPanel = 5;

function inFilter(task: Task, filter: TaskFilter): boolean {
  if (filter === "open") return !isSettledTask(task);
  if (filter === "needs_you") return task.state === TaskNeedsYou;
  if (filter === "review") return task.state === TaskReview;
  if (filter === "closed") return isSettledTask(task);
  return true;
}

export function sortedTasks(tasks: readonly Task[]): Task[] {
  return [...openTasks(tasks), ...tasks.filter(isSettledTask)];
}

export function matchingTasks(tasks: readonly Task[], filter: TaskFilter, query: string): Task[] {
  const words = searchWords(query);
  return sortedTasks(tasks).filter(
    (task) => inFilter(task, filter) && containsAll([task.title, task.notes], words),
  );
}
