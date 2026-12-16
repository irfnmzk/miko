import { useEffect } from "react";

import { listThreads } from "~/api/client";
import type { Thread } from "~/api/types";
import { replaceThreads, useThreadsStore } from "~/state/threads-store";

const noThreads: Thread[] = [];

export function useBotThreads(botId: string): Thread[] {
  const threads = useThreadsStore((state) => state.threadsByBot[botId]) ?? noThreads;

  useEffect(() => {
    let current = true;
    listThreads(botId)
      .then((loaded) => {
        if (current) replaceThreads(botId, loaded);
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [botId]);

  return threads;
}
