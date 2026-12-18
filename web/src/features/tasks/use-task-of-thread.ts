import type { Task } from "~/api/types";
import { useTasksStore } from "~/state/tasks-store";

function findInLists(lists: Record<string, Task[]>, threadId: string): Task | null {
  for (const tasks of Object.values(lists)) {
    const found = tasks.find((task) => task.thread?.id === threadId);
    if (found !== undefined) return found;
  }
  return null;
}

export function useTaskOfThread(threadId: string): Task | null {
  return useTasksStore(
    (state) => findInLists(state.tasksByBot, threadId) ?? findInLists(state.tasksByGroup, threadId),
  );
}
