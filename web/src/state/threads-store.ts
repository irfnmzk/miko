import { create } from "zustand";

import type { Thread } from "~/api/types";

interface ThreadsState {
  threadsByBot: Record<string, Thread[]>;
}

export const useThreadsStore = create<ThreadsState>(() => ({
  threadsByBot: {},
}));

export function replaceThreads(botId: string, threads: Thread[]) {
  useThreadsStore.setState((state) => ({
    threadsByBot: { ...state.threadsByBot, [botId]: threads },
  }));
}

export function findThread(threadId: string): Thread | null {
  for (const threads of Object.values(useThreadsStore.getState().threadsByBot)) {
    const found = threads.find((thread) => thread.id === threadId);
    if (found) return found;
  }
  return null;
}

export function useThread(threadId: string): Thread | null {
  return useThreadsStore((state) => {
    for (const threads of Object.values(state.threadsByBot)) {
      const found = threads.find((thread) => thread.id === threadId);
      if (found) return found;
    }
    return null;
  });
}
