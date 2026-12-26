import type { Task } from "~/api/types";

import type { Routes } from "@/navigation/routes";

export function taskChatRoute(server: string, task: Task): Routes["Chat"] | null {
  if (task.thread === undefined) return null;
  return {
    server,
    sessionId: task.thread.sessionId,
    botId: task.botId,
    title: task.title,
    taskId: task.id,
  };
}
