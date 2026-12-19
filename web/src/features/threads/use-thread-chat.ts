import type { Session, Task, TaskThread } from "~/api/types";
import { TaskWorking } from "~/api/types";
import { useSessionChat } from "~/features/chat/use-session-chat";
import { useSessionsStore } from "~/state/sessions-store";

function sessionFromTask(task: Task, thread: TaskThread): Session {
  return {
    id: thread.sessionId,
    title: task.title,
    location: "bot",
    cwd: "",
    harness: "",
    model: "",
    modelOptions: {},
    running: task.state === TaskWorking,
    canSteer: false,
    background: [],
    createdAt: task.createdAt,
    updatedAt: task.updatedAt,
  };
}

export function useThreadChat(task: Task, thread: TaskThread) {
  const chat = useSessionChat(thread.sessionId);
  const known = useSessionsStore((state) => state.botSessions[thread.sessionId]);
  const session = known
    ? { ...known, running: known.running || task.state === TaskWorking }
    : sessionFromTask(task, thread);
  return { ...chat, session };
}
