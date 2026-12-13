import { useSessionsStore } from "~/state/sessions-store";

export function useSessionFolder(sessionId: string): string {
  return useSessionsStore(
    (state) => state.sessions.find((session) => session.id === sessionId)?.cwd ?? "",
  );
}
