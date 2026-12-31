import type { Task } from "~/api/types";
import { TaskNeedsYou, TaskReview } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

import type { TaskListEntry } from "@/tasks/task-list-rows";

export const taskFilters = [
  { value: "open", label: "Open" },
  { value: "needs_you", label: "Needs you" },
  { value: "review", label: "Ready" },
  { value: "closed", label: "Closed" },
  { value: "all", label: "All" },
] as const;

export type TaskFilter = (typeof taskFilters)[number]["value"];

export interface TaskEntryLists {
  open: TaskListEntry[];
  settled: TaskListEntry[];
}

export interface TaskFilterGroup {
  title: string;
  entries: TaskListEntry[];
}

export function taskFilterLabel(filter: TaskFilter): string {
  if (filter === "open") return "Open";
  if (filter === "needs_you") return "Needs you";
  if (filter === "review") return "Ready";
  if (filter === "closed") return "Closed";
  return "All";
}

export function taskMatchesFilter(task: Task, filter: TaskFilter): boolean {
  if (filter === "open") return !isSettledTask(task);
  if (filter === "needs_you") return task.state === TaskNeedsYou;
  if (filter === "review") return task.state === TaskReview;
  if (filter === "closed") return isSettledTask(task);
  return true;
}

export function taskFilterGroups(lists: TaskEntryLists, filter: TaskFilter): TaskFilterGroup[] {
  if (filter === "all") {
    return [
      { title: "Open", entries: lists.open },
      { title: "Done", entries: lists.settled },
    ].filter((group) => group.entries.length > 0);
  }

  const entries = [...lists.open, ...lists.settled].filter((entry) =>
    taskMatchesFilter(entry.task, filter),
  );
  if (entries.length === 0) return [];
  return [{ title: taskFilterLabel(filter), entries }];
}
