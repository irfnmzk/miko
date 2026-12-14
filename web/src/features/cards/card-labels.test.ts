import { describe, expect, it } from "vite-plus/test";

import type { Card, Item } from "~/api/types";
import { isPendingCard, settledCardLabel } from "~/features/cards/card-labels";

function card(kind: string, patch: Partial<Card>, text = "Send the invoice"): Item {
  return {
    id: "card",
    sessionId: "chat",
    kind,
    role: "assistant",
    text,
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
    card: { state: "pending", choices: [], answer: "", botId: "w", ...patch },
  };
}

describe("card labels", () => {
  it("knows a waiting card", () => {
    expect(isPendingCard(card("approval", {}))).toBe(true);
    expect(isPendingCard(card("approval", { state: "allowed" }))).toBe(false);
  });

  it("sums up an answered card in one line", () => {
    expect(settledCardLabel(card("approval", { state: "allowed" }))).toBe(
      "Allowed: Send the invoice",
    );
    expect(settledCardLabel(card("approval", { state: "denied" }))).toBe(
      "Denied: Send the invoice",
    );
    expect(
      settledCardLabel(card("question", { state: "answered", answer: "Team" }, "Which plan?")),
    ).toBe("Which plan? → Team");
  });
});
