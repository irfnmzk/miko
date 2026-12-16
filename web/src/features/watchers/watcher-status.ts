import type { Watcher } from "~/api/types";

export function watcherNote(watcher: Watcher, locale?: string): string | null {
  if (watcher.paused && watcher.pausedReason) return `Paused because ${watcher.pausedReason}`;
  if (watcher.paused) return null;
  if (watcher.lastError) return `Last check failed: ${watcher.lastError}`;
  if (watcher.sleeping && watcher.nextCheckAt) {
    const time = new Date(watcher.nextCheckAt).toLocaleTimeString(locale, {
      hour: "2-digit",
      minute: "2-digit",
    });
    return `Sleeping until ${time}`;
  }
  return null;
}

export function watcherNoteIsWarning(watcher: Watcher): boolean {
  return Boolean(
    (watcher.paused && watcher.pausedReason) || (!watcher.paused && watcher.lastError),
  );
}
