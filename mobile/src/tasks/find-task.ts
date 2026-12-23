import type { Task } from "~/api/types";

export function findTaskOfThread(
  tasksByBot: Record<string, Task[]>,
  threadId: string,
): Task | null {
  for (const tasks of Object.values(tasksByBot)) {
    const found = tasks.find((task) => task.thread?.id === threadId);
    if (found) return found;
  }
  return null;
}
