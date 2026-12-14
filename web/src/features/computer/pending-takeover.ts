import type { Item } from "~/api/types";
import { ItemTakeover, TakeoverPending, TakeoverSkipped } from "~/api/types";

export function isPendingTakeover(item: Item): boolean {
  return item.kind === ItemTakeover && item.takeover?.state === TakeoverPending;
}

export function lastPendingTakeover(items: Item[]): Item | null {
  return items.findLast(isPendingTakeover) ?? null;
}

export function settledTakeoverLabel(item: Item): string {
  return item.takeover?.state === TakeoverSkipped ? "Skipped" : "Done";
}
