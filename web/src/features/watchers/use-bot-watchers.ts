import { useEffect } from "react";

import { listWatchers } from "~/api/client";
import type { Watcher } from "~/api/types";
import { replaceWatchers, useWatchersStore } from "~/state/watchers-store";

export function useBotWatchers(botId: string): Watcher[] | null {
  const watchers = useWatchersStore((state) => state.watchersByBot[botId]) ?? null;

  useEffect(() => {
    let current = true;
    listWatchers(botId)
      .then((loaded) => {
        if (current) replaceWatchers(botId, loaded);
      })
      .catch(() => undefined);
    return () => {
      current = false;
    };
  }, [botId]);

  return watchers;
}
