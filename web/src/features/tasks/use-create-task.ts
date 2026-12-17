import { useOpenTaskDraft } from "~/features/tasks/use-open-task-draft";
import { newTaskDraft } from "~/features/threads/thread-search";

export function useCreateTask() {
  const openDraft = useOpenTaskDraft();
  return (botId: string) => openDraft(botId, newTaskDraft);
}
