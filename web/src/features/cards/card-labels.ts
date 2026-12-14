import type { Item } from "~/api/types";
import { CardAllowed, CardDenied, CardPending } from "~/api/types";

export function isPendingCard(item: Item): boolean {
  return item.card?.state === CardPending;
}

export function settledCardLabel(item: Item): string {
  const state = item.card?.state;
  if (state === CardAllowed) return `Allowed: ${item.text}`;
  if (state === CardDenied) return `Denied: ${item.text}`;
  return `${item.text} → ${item.card?.answer ?? ""}`;
}
