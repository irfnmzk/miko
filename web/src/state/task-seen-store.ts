import { create } from "zustand";

const storageKey = "miko.taskSeen";

function readSeen(): Record<string, string> {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "{}");
    if (typeof saved !== "object" || saved === null) return {};
    return Object.fromEntries(
      Object.entries(saved).filter(
        (entry): entry is [string, string] => typeof entry[1] === "string",
      ),
    );
  } catch {
    return {};
  }
}

function saveSeen(seen: Record<string, string>) {
  try {
    localStorage.setItem(storageKey, JSON.stringify(seen));
  } catch {
    return;
  }
}

export const useTaskSeenStore = create<{ seen: Record<string, string> }>(() => ({
  seen: readSeen(),
}));

export function markTaskSeen(threadId: string, at: string) {
  const current = useTaskSeenStore.getState().seen[threadId];
  if (current !== undefined && current >= at) return;
  const seen = { ...useTaskSeenStore.getState().seen, [threadId]: at };
  useTaskSeenStore.setState({ seen });
  saveSeen(seen);
}
