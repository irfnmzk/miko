import { useParams, useSearch } from "@tanstack/react-router";

import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { sidebarThreadTasks } from "~/features/tasks/task-state";
import { openThreadId } from "~/features/threads/thread-search";

export function useSidebarThreads(botId: string) {
  const tasks = useBotTasks(botId) ?? [];
  const params = useParams({ strict: false });
  const search = useSearch({ strict: false });
  const activeThreadId = openThreadId(params, search);
  return { tasks: sidebarThreadTasks(tasks, activeThreadId), activeThreadId };
}
