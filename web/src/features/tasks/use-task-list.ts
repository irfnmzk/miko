import { useState } from "react";

import type { Task } from "~/api/types";
import { matchingTasks, type TaskFilter } from "~/features/tasks/task-list";
import { useScreens } from "~/lib/use-screens";

export function useTaskList(tasks: readonly Task[]) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<TaskFilter>("open");
  const matching = matchingTasks(tasks, filter, query);
  const screens = useScreens(matching);

  return {
    query,
    filter,
    search: (next: string) => {
      setQuery(next);
      screens.reset();
    },
    changeFilter: (next: TaskFilter) => {
      setFilter(next);
      screens.reset();
    },
    matchingCount: matching.length,
    ...screens,
  };
}
