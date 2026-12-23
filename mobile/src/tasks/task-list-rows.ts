import type { Bot, Task } from "~/api/types";
import { isSettledTask } from "~/features/tasks/task-state";

import type { LiveWorkspace } from "@/live/live-store";
import type { Workspace } from "@/workspaces/workspaces-store";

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
  byServer: Record<string, LiveWorkspace>,
): TaskListEntry[] {
  const several = workspaces.length > 1;
  return workspaces.flatMap((workspace) => {
    const live = byServer[workspace.server];
    if (live === undefined) return [];
    return live.bots.flatMap((bot) => {
      const place = several ? `${bot.name} in ${workspace.name}` : bot.name;
      return (live.tasksByBot[bot.id] ?? []).map((task) => ({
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
