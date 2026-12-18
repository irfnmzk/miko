import { useEffect } from "react";

import type { Item, TaskThread } from "~/api/types";
import { markTaskSeen } from "~/state/task-seen-store";

export function useMarkTaskSeen(thread: TaskThread, items: readonly Item[]) {
  const latest = items.at(-1)?.updatedAt ?? "";
  const lastReply = thread.lastReply;

  useEffect(() => {
    const seenAt = [latest, lastReply, new Date().toISOString()].toSorted().at(-1) ?? "";
    markTaskSeen(thread.id, seenAt);
  }, [thread.id, latest, lastReply]);
}
