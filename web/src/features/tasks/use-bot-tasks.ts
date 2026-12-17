import { useEffect } from "react";

import { listTasks } from "~/api/client";
import type { Task } from "~/api/types";
import { replaceTasks, useTasksStore } from "~/state/tasks-store";

export function useBotTasks(botId: string): Task[] | null {
  const tasks = useTasksStore((state) => state.tasksByBot[botId]) ?? null;
  const loaded = tasks !== null;

  useEffect(() => {
    if (loaded) return undefined;
    let current = true;
    listTasks(botId)
      .then((listed) => {
        if (current) replaceTasks(botId, listed);
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [botId, loaded]);

  return tasks;
}
