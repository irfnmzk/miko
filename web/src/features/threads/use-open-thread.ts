import { useNavigate } from "@tanstack/react-router";

import { useSideBySideThreads } from "~/features/threads/use-side-by-side-threads";

export function useOpenThread() {
  const navigate = useNavigate();
  const sideBySide = useSideBySideThreads();

  return (botId: string, threadId: string) => {
    if (sideBySide) {
      void navigate({ to: "/bots/$botId", params: { botId }, search: { thread: threadId } });
      return;
    }
    void navigate({
      to: "/bots/$botId/threads/$threadId",
      params: { botId, threadId },
      search: { from: "main" },
    });
  };
}
