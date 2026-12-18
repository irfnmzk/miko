import type { Task } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

const taskHrefPattern = /^task:([A-Za-z0-9]+)$/;

export function taskIdOfHref(href: unknown): string | null {
  if (typeof href !== "string") return null;
  return taskHrefPattern.exec(href.trim())?.[1] ?? null;
}

export function findTask(tasksByOwner: Record<string, Task[]>, taskId: string): Task | null {
  for (const tasks of Object.values(tasksByOwner)) {
    const found = tasks.find((task) => task.id === taskId);
    if (found) return found;
  }
  return null;
}

export type TaskLinkTarget =
  | { kind: "thread"; botId: string; threadId: string }
  | { kind: "draft"; botId: string; taskId: string }
  | { kind: "none" };

export function taskLinkTarget(task: Task | null): TaskLinkTarget {
  if (task === null) return { kind: "none" };
  if (task.thread) return { kind: "thread", botId: task.botId, threadId: task.thread.id };
  if (isSettledTask(task) || task.botId === "") return { kind: "none" };
  return { kind: "draft", botId: task.botId, taskId: task.id };
}
