import { create } from "zustand";

import type { Task } from "~/api/types";

interface TasksState {
  tasksByBot: Record<string, Task[]>;
  tasksByGroup: Record<string, Task[]>;
}

export const useTasksStore = create<TasksState>(() => ({
  tasksByBot: {},
  tasksByGroup: {},
}));

export function replaceGroupTasks(groupId: string, tasks: Task[]) {
  useTasksStore.setState((state) => ({
    tasksByGroup: { ...state.tasksByGroup, [groupId]: tasks },
  }));
}

export function replaceTasks(botId: string, tasks: Task[]) {
  useTasksStore.setState((state) => ({
    tasksByBot: { ...state.tasksByBot, [botId]: tasks },
  }));
}

export function withTask(tasks: readonly Task[], task: Task): Task[] {
  return [task, ...tasks.filter((each) => each.id !== task.id)];
}

export function upsertTask(task: Task) {
  useTasksStore.setState((state) => ({
    tasksByBot: {
      ...state.tasksByBot,
      [task.botId]: withTask(state.tasksByBot[task.botId] ?? [], task),
    },
  }));
}

export function findTaskByThread(
  tasksByBot: Record<string, Task[]>,
  threadId: string,
): Task | null {
  for (const tasks of Object.values(tasksByBot)) {
    const found = tasks.find((task) => task.thread?.id === threadId);
    if (found) return found;
  }
  return null;
}
