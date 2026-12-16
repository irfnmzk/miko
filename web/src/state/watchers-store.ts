import { create } from "zustand";

import type { Watcher } from "~/api/types";

interface WatchersState {
  watchersByBot: Record<string, Watcher[]>;
}

export const useWatchersStore = create<WatchersState>(() => ({
  watchersByBot: {},
}));

export function replaceWatchers(botId: string, watchers: Watcher[]) {
  useWatchersStore.setState((state) => ({
    watchersByBot: { ...state.watchersByBot, [botId]: watchers },
  }));
}
