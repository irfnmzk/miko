import type { Task } from "~/api/types";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { newTaskDraft } from "~/features/threads/thread-search";

export function useTaskDraft(botId: string, draft: string) {
  const tasks = useBotTasks(botId);
  const isNew = draft === newTaskDraft;
  const task: Task | null = isNew ? null : (tasks?.find((each) => each.id === draft) ?? null);
  return { isNew, task, loaded: isNew || tasks !== null };
}
