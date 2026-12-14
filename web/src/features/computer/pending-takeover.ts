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

export function lastPendingTakeover(items: Item[]): Item | null {
  return items.findLast(isPendingTakeover) ?? null;
}

export function settledTakeoverLabel(item: Item): string {
  return settledLabels[item.takeover?.state ?? ""] ?? "Done";
}
