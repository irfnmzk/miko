import { useState } from "react";

import { deleteWatcher, describeError, setWatcherPaused } from "~/api/client";
import type { Watcher } from "~/api/types";

export function useWatcherActions(watcher: Watcher) {
  const [error, setError] = useState<string | null>(null);

  async function attempt(action: () => Promise<void>, failure: string) {
    setError(null);
    try {
      await action();
    } catch (cause) {
      setError(describeError(cause, failure));
    }
  }

  return {
    error,
    togglePaused: () =>
      attempt(() => setWatcherPaused(watcher.id, !watcher.paused), "Could not change the watcher."),
    remove: () => attempt(() => deleteWatcher(watcher.id), "Could not delete the watcher."),
  };
}
