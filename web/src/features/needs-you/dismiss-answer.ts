import type { ItemKind, TakeoverState } from "~/api/types";
import {
  ItemApproval,
  ItemComputer,
  ItemConnection,
  ItemSecret,
  ItemSignIn,
  ItemTakeover,
  TakeoverSkipped,
} from "~/api/types";

export type DismissAnswer =
  | { kind: "card"; answer: string }
  | { kind: "takeover"; answer: TakeoverState }
  | { kind: "connection" }
  | { kind: "computer" }
  | { kind: "secret" };

export const dismissedQuestionAnswer = "Dismissed without an answer";

export function dismissAnswer(kind: ItemKind): DismissAnswer {
  if (kind === ItemTakeover) return { kind: "takeover", answer: TakeoverSkipped };
  if (kind === ItemApproval) return { kind: "card", answer: "deny" };
  if (kind === ItemConnection) return { kind: "connection" };
  if (kind === ItemComputer) return { kind: "computer" };
  if (kind === ItemSecret) return { kind: "secret" };
  if (kind === ItemSignIn) return { kind: "card", answer: "skip" };
  return { kind: "card", answer: dismissedQuestionAnswer };
}
