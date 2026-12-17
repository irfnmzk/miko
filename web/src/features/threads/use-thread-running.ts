import type { Task } from "~/api/types";
import { TaskWorking } from "~/api/types";
import { useSessionsStore } from "~/state/sessions-store";

export function useThreadRunning(task: Task): boolean {
  const sessionId = task.thread?.sessionId ?? "";
  const running = useSessionsStore((state) => state.botSessions[sessionId]?.running ?? false);
  return running || task.state === TaskWorking;
}
