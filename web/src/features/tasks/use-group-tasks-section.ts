import { useState } from "react";

import { tasksShownInPanel } from "~/features/tasks/task-list";
import { openTasks } from "~/features/tasks/task-state";
import { useGroupTasks } from "~/features/tasks/use-group-tasks";

export function useGroupTasksSection(groupId: string) {
  const tasks = useGroupTasks(groupId) ?? [];
  const open = openTasks(tasks);
  const shown = open.slice(0, tasksShownInPanel);
  const [listOpen, setListOpen] = useState(false);

  return {
    tasks,
    openCount: open.length,
    shown,
    hiddenCount: tasks.length - shown.length,
    listOpen,
    setListOpen,
  };
}
