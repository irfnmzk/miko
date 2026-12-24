import type { ThreadMention } from "~/api/types";
import { taskLineState } from "~/features/tasks/task-line-state";

import { useLive } from "@/live/use-live";
import { findTaskOfThread } from "@/tasks/find-task";
import { stateTextClass } from "@/tasks/task-state-text";
import { useBotTasksLoaded } from "@/tasks/use-bot-tasks";
import { useOpenTask } from "@/tasks/use-open-task";
import { useServer } from "@/workspaces/server-context";

export function useThreadLine(thread: ThreadMention) {
  useBotTasksLoaded(thread.botId);
  const task = useLive((live) => findTaskOfThread(live.tasksByBot, thread.id));
  const open = useOpenTask();
  const server = useServer();
  return {
    title: task?.title ?? thread.title,
    state: task === null ? null : taskLineState(task, undefined).label,
    stateClass: task === null ? "" : stateTextClass(task),
    open: task === null ? undefined : () => open(server, task),
  };
}
