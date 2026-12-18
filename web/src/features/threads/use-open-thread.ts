import { useNavigate } from "@tanstack/react-router";

import { useRouteGroup } from "~/features/threads/use-route-group";
import { useSideBySideThreads } from "~/features/threads/use-side-by-side-threads";

export function useOpenThread() {
  const navigate = useNavigate();
  const sideBySide = useSideBySideThreads();
  const groupId = useRouteGroup();

  return (botId: string, threadId: string) => {
    if (sideBySide && groupId !== null) {
      void navigate({
        to: "/groups/$groupId",
        params: { groupId },
        search: { bot: botId, thread: threadId },
      });
      return;
    }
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
