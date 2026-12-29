import type { CardState, ComputerCard, ConnectionCardState, Item, SecretCard } from "~/api/types";
import {
  CardAllowed,
  CardDenied,
  CardDone,
  CardPending,
  CardSkipped,
  ComputerCardDone,
  ComputerCardFailed,
  ComputerCardRejected,
  ComputerCardReplaced,
  ComputerCardWorking,
  ConnectionCardAllowed,
  ConnectionCardConnected,
  ConnectionCardDenied,
  ConnectionCardDismissed,
  SecretCardApproved,
  SecretCardRejected,
  SecretCardSave,
  SecretCardSaved,
} from "~/api/types";
import type { CardStatusKind } from "~/features/cards/card-status";

export interface SettledStatus {
  kind: CardStatusKind;
  text: string;
}

export type ApprovalAnswer = "allow" | "always_allow" | "deny";

export interface AllowChoice {
  answer: ApprovalAnswer;
  label: string;
}

export function isPendingCard(item: Item): boolean {
  return item.card?.state === CardPending;
}

export function allowChoice(item: Item): AllowChoice {
  if (item.card?.canAlwaysAllow) return { answer: "always_allow", label: "Always allow" };
  return { answer: "allow", label: item.card?.proposal ? "Yes" : "Allow" };
}

export function alwaysAllowNote(item: Item): string | undefined {
  if (!item.card?.canAlwaysAllow || !isPendingCard(item)) return undefined;
  return "Always allow covers every later use of this tool by your bots.";
}

export function chosenApproval(item: Item): ApprovalAnswer | null {
  const state = item.card?.state;
  if (state === CardAllowed) return "allow";
  if (state === CardDenied) return "deny";
  return null;
}

export function approvalCardStatus(item: Item): SettledStatus | null {
  const state = item.card?.state;
  if (item.card?.alwaysAllowed) return { kind: "positive", text: "Always allowed" };
  if (state === CardAllowed) {
    return { kind: "positive", text: item.card?.proposal ? "Started" : "Allowed" };
  }
  if (state === CardDenied) return { kind: "negative", text: "Denied" };
  if (state === CardSkipped) return { kind: "negative", text: "Skipped" };
  return null;
}

export function questionCardStatus(item: Item): SettledStatus | null {
  if (isPendingCard(item)) return null;
  if (item.card?.state === CardSkipped) return { kind: "negative", text: "Skipped" };
  return { kind: "answered", text: item.card?.answer || "Answered" };
}

const connectionStatuses: Record<string, SettledStatus> = {
  [ConnectionCardConnected]: { kind: "positive", text: "Connected" },
  [ConnectionCardAllowed]: { kind: "positive", text: "Allowed" },
  [ConnectionCardDenied]: { kind: "negative", text: "Denied" },
  [ConnectionCardDismissed]: { kind: "negative", text: "Not now" },
};

export function connectionCardStatus(state: ConnectionCardState): SettledStatus | null {
  return connectionStatuses[state] ?? null;
}

export function signInCardStatus(state: CardState | undefined): SettledStatus | null {
  if (state === CardDone) return { kind: "positive", text: "Signed in" };
  if (state === CardSkipped) return { kind: "negative", text: "Skipped" };
  return null;
}

export function computerCardStatus(card: ComputerCard): SettledStatus | null {
  if (card.state === ComputerCardWorking) {
    return { kind: "answered", text: card.progress === "" ? "Working…" : card.progress };
  }
  if (card.state === ComputerCardDone) return { kind: "positive", text: "Done" };
  if (card.state === ComputerCardFailed) {
    return { kind: "negative", text: card.error === "" ? "Failed" : `Failed: ${card.error}` };
  }
  if (card.state === ComputerCardRejected) return { kind: "negative", text: "Rejected" };
  if (card.state === ComputerCardReplaced)
    return { kind: "negative", text: "Replaced by a newer request" };
  return null;
}

export function secretCardStatus(card: SecretCard): SettledStatus | null {
  if (card.state === SecretCardApproved) return { kind: "positive", text: "Approved" };
  if (card.state === SecretCardSaved) return { kind: "positive", text: "Saved" };
  if (card.state !== SecretCardRejected) return null;
  return { kind: "negative", text: card.action === SecretCardSave ? "Closed" : "Rejected" };
}
