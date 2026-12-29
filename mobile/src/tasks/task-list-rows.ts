import type { Bot, Task } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

import type { Workspace } from "@/workspaces/workspaces-store";

export interface TaskListSource {
  bots: Bot[];
  tasksByBot: Record<string, Task[]>;
}

export interface TaskListEntry {
  key: string;
  server: string;
  botId: string;
  bot: Bot;
  task: Task;
  place: string;
}

export function taskEntries(
  workspaces: Workspace[],
  sources: readonly TaskListSource[],
): TaskListEntry[] {
  const several = workspaces.length > 1;
  return workspaces.flatMap((workspace, index) => {
    const source = sources[index];
    if (source === undefined) return [];
    return source.bots.flatMap((bot) => {
      const place = several ? `${bot.name} in ${workspace.name}` : bot.name;
      return (source.tasksByBot[bot.id] ?? []).map((task) => ({
        key: `${workspace.server}-${task.id}`,
        server: workspace.server,
        botId: bot.id,
        bot,
        task,
        place,
      }));
    });
  });
}

export function splitEntries(entries: TaskListEntry[]) {
  const newestFirst = entries.toSorted((left, right) =>
    right.task.updatedAt.localeCompare(left.task.updatedAt),
  );
  return {
    open: newestFirst.filter((entry) => !isSettledTask(entry.task)),
    settled: newestFirst.filter((entry) => isSettledTask(entry.task)),
  };
}
