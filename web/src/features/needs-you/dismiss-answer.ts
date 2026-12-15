import type { ItemKind, TakeoverState } from "~/api/types";
import {
  ItemApproval,
  ItemConnection,
  ItemSignIn,
  ItemTakeover,
  TakeoverSkipped,
} from "~/api/types";

export type DismissAnswer =
  | { kind: "card"; answer: string }
  | { kind: "takeover"; answer: TakeoverState }
  | { kind: "connection" };

export const dismissedQuestionAnswer = "Dismissed without an answer";

export function dismissAnswer(kind: ItemKind): DismissAnswer {
  if (kind === ItemTakeover) return { kind: "takeover", answer: TakeoverSkipped };
  if (kind === ItemApproval) return { kind: "card", answer: "deny" };
  if (kind === ItemConnection) return { kind: "connection" };
  if (kind === ItemSignIn) return { kind: "card", answer: "skip" };
  return { kind: "card", answer: dismissedQuestionAnswer };
}
