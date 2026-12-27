import type { Task, TaskState } from "~/api/types";
import { TaskBlocked, TaskNeedsYou, TaskReview, TaskTodo, TaskWorking } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

export interface TaskGroup {
  key: string;
  label: string;
  tasks: Task[];
}

const groups: { key: string; label: string; states: TaskState[] }[] = [
  { key: "needs_you", label: "Needs you", states: [TaskNeedsYou] },
  { key: "ready", label: "Ready", states: [TaskReview] },
  { key: "working", label: "Working", states: [TaskWorking] },
  { key: "todo", label: "To do", states: [TaskTodo] },
  { key: "blocked", label: "Blocked", states: [TaskBlocked] },
];

function newestFirst(tasks: readonly Task[]): Task[] {
  return tasks.toSorted((a, b) => b.updatedAt.localeCompare(a.updatedAt));
}

export function taskGroups(tasks: readonly Task[]): TaskGroup[] {
  return groups
    .map((group) => ({
      key: group.key,
      label: group.label,
      tasks: newestFirst(tasks.filter((task) => group.states.includes(task.state))),
    }))
    .filter((group) => group.tasks.length > 0);
}

export function settledCount(tasks: readonly Task[]): number {
  return tasks.filter(isSettledTask).length;
}

function firstLine(text: string): string {
  return (
    text
      .split("\n")
      .map((line) => line.trim())
      .find((line) => line !== "" && !line.startsWith("::miko-page{")) ?? ""
  );
}

function plainText(line: string): string {
  return line
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/^([#>\-*\s]|\d+[.)]\s)+/, "")
    .replace(/[*_`]/g, "");
}

export function taskDetailLine(task: Task): string {
  return plainText(
    firstLine(task.summary) || firstLine(task.thread?.summary ?? "") || firstLine(task.notes),
  );
}
