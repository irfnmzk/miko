import { openTasks } from "~/features/tasks/task-state";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";

export function useOpenTaskCount(botId: string): number {
  return openTasks(useBotTasks(botId) ?? []).length;
}
