import { useBotTasks } from "~/features/tasks/use-bot-tasks";

export function useThreadTask(botId: string, threadId: string) {
  const tasks = useBotTasks(botId);
  const task = tasks?.find((each) => each.thread?.id === threadId) ?? null;
  return { task, thread: task?.thread ?? null, loaded: tasks !== null };
}
