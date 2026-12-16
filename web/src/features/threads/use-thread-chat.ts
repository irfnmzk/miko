import type { Session, Thread } from "~/api/types";
import { useSessionChat } from "~/features/chat/use-session-chat";
import { useSessionsStore } from "~/state/sessions-store";

function sessionFromThread(thread: Thread): Session {
  return {
    id: thread.sessionId,
    title: thread.title,
    location: "bot",
    cwd: "",
    harness: "",
    model: "",
    modelOptions: {},
    running: thread.running,
    createdAt: thread.createdAt,
    updatedAt: thread.createdAt,
  };
}

export function useThreadChat(thread: Thread) {
  const chat = useSessionChat(thread.sessionId);
  const known = useSessionsStore((state) => state.botSessions[thread.sessionId]);
  const session = known
    ? { ...known, running: known.running || thread.running }
    : sessionFromThread(thread);
  return { ...chat, session };
}
