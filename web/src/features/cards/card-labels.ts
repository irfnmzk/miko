import type { Item } from "~/api/types";
import { CardAllowed, CardDenied, CardPending } from "~/api/types";

export type ApprovalAnswer = "allow" | "deny";

export function isPendingCard(item: Item): boolean {
  return item.card?.state === CardPending;
}

export function chosenApproval(item: Item): ApprovalAnswer | null {
  const state = item.card?.state;
  if (state === CardAllowed) return "allow";
  if (state === CardDenied) return "deny";
  return null;
}

export function settledAnswer(item: Item): string | null {
  if (isPendingCard(item)) return null;
  return item.card?.answer ?? "";
}
