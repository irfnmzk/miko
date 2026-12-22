import type { Task } from "~/api/types";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";

function taskOfThread(tasks: readonly Task[] | null | undefined, threadId: string): Task | null {
  return tasks?.find((each) => each.thread?.id === threadId) ?? null;
}

export function useThreadTask(botId: string, threadId: string) {
  const tasks = useBotTasks(botId);
  const task = taskOfThread(tasks, threadId);
  return { task, thread: task?.thread ?? null, loaded: tasks !== null };
}
