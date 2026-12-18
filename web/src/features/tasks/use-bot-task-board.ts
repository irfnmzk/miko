import { useMemo, useState } from "react";

import type { Bot } from "~/api/types";
import { settledCount, taskGroups } from "~/features/tasks/task-groups";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { useCreateTask } from "~/features/tasks/use-create-task";

const noTasks: never[] = [];

export function useBotTaskBoard(bot: Bot) {
  const tasks = useBotTasks(bot.id) ?? noTasks;
  const createTask = useCreateTask();
  const [listOpen, setListOpen] = useState(false);
  const groups = useMemo(() => taskGroups(tasks), [tasks]);

  return {
    tasks,
    groups,
    doneCount: settledCount(tasks),
    newTask: () => createTask(bot.id),
    listOpen,
    setListOpen,
  };
}
