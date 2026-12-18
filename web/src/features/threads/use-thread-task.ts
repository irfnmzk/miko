import type { Task } from "~/api/types";
import { useBotTasks } from "~/features/tasks/use-bot-tasks";
import { useTasksStore } from "~/state/tasks-store";

function taskOfThread(tasks: readonly Task[] | null | undefined, threadId: string): Task | null {
  return tasks?.find((each) => each.thread?.id === threadId) ?? null;
}

export function useThreadTask(botId: string, threadId: string) {
  const tasks = useBotTasks(botId);
  const groupTask = useTasksStore((state) => {
    for (const groupTasks of Object.values(state.tasksByGroup)) {
      const found = taskOfThread(groupTasks, threadId);
      if (found !== null) return found;
    }
    return null;
  });
  const task = taskOfThread(tasks, threadId) ?? groupTask;
  return { task, thread: task?.thread ?? null, loaded: tasks !== null };
}
