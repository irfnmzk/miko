import { useNavigate } from "@tanstack/react-router";

import { startThread } from "~/api/client";

export function useStartThread() {
  const navigate = useNavigate();

  return async (botId: string) => {
    try {
      const started = await startThread(botId);
      void navigate({
        to: "/bots/$botId/threads/$threadId",
        params: { botId, threadId: started.id },
      });
    } catch (error) {
      console.error("Could not start the thread.", error);
    }
  };
}
