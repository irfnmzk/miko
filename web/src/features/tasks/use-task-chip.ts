import { findTask, taskLinkTarget } from "~/features/tasks/task-link";
import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";
import { useOpenThread } from "~/features/threads/use-open-thread";
import { useTasksStore } from "~/state/tasks-store";

export function useTaskChip(taskId: string): { open: (() => void) | null } {
  const task = useTasksStore(
    (state) => findTask(state.tasksByBot, taskId) ?? findTask(state.tasksByGroup, taskId),
  );
  const openThread = useOpenThread();
  const openDraft = useOpenTaskDraft();
  const target = taskLinkTarget(task);
  if (target.kind === "thread") return { open: () => openThread(target.botId, target.threadId) };
  if (target.kind === "draft") return { open: () => openDraft(target.botId, target.taskId) };
  return { open: null };
}
