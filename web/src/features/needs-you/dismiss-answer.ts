import type { ItemKind, TakeoverState } from "~/api/types";
import { ItemApproval, ItemTakeover, TakeoverSkipped } from "~/api/types";

export type DismissAnswer =
  | { kind: "card"; answer: string }
  | { kind: "takeover"; answer: TakeoverState };

export const dismissedQuestionAnswer = "Dismissed without an answer";

export function dismissAnswer(kind: ItemKind): DismissAnswer {
  if (kind === ItemTakeover) return { kind: "takeover", answer: TakeoverSkipped };
  if (kind === ItemApproval) return { kind: "card", answer: "deny" };
  return { kind: "card", answer: dismissedQuestionAnswer };
}
