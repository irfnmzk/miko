import type { Item } from "~/api/types";
import {
  ItemTakeover,
  TakeoverCancelled,
  TakeoverExpired,
  TakeoverPending,
  TakeoverReplaced,
  TakeoverSkipped,
} from "~/api/types";

const settledLabels: Record<string, string> = {
  [TakeoverSkipped]: "Skipped",
  [TakeoverCancelled]: "Cancelled",
  [TakeoverReplaced]: "Replaced",
  [TakeoverExpired]: "Expired",
};

export function isPendingTakeover(item: Item): boolean {
  return item.kind === ItemTakeover && item.takeover?.state === TakeoverPending;
}

export interface TakeoverOwner {
  id: string;
  sessionId: string;
}

export function isTakeoverOf(item: Item, owner: TakeoverOwner): boolean {
  const botId = item.takeover?.botId ?? "";
  if (botId !== "") return botId === owner.id;
  return item.sessionId === owner.sessionId;
}

export function pendingTakeoverOf(
  itemsBySession: Record<string, Item[]>,
  owner: TakeoverOwner,
): Item | null {
  let newest: Item | null = null;
  for (const items of Object.values(itemsBySession)) {
    for (const item of items) {
      if (!isPendingTakeover(item) || !isTakeoverOf(item, owner)) continue;
      if (newest === null || item.createdAt > newest.createdAt) newest = item;
    }
  }
  return newest;
}

export function settledTakeoverLabel(item: Item): string {
  return settledLabels[item.takeover?.state ?? ""] ?? "Done";
}
