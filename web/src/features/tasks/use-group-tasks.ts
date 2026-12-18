import { useEffect } from "react";

import { listGroupTasks } from "~/api/client";
import type { Task } from "~/api/types";
import { replaceGroupTasks, useTasksStore } from "~/state/tasks-store";

export function useGroupTasks(groupId: string): Task[] | null {
  const tasks = useTasksStore((state) => state.tasksByGroup[groupId]) ?? null;
  const loaded = tasks !== null;

  useEffect(() => {
    if (loaded) return undefined;
    let current = true;
    listGroupTasks(groupId)
      .then((listed) => {
        if (current) replaceGroupTasks(groupId, listed);
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [groupId, loaded]);

  return tasks;
}
