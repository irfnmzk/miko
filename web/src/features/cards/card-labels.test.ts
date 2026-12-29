import { describe, expect, it } from "vite-plus/test";

import type { Card, Item } from "~/api/types";
import {
  allowChoice,
  alwaysAllowNote,
  approvalCardStatus,
  chosenApproval,
  computerCardStatus,
  connectionCardStatus,
  isPendingCard,
  questionCardStatus,
  secretCardStatus,
  signInCardStatus,
} from "~/features/cards/card-labels";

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

  it("knows which approval button was pressed", () => {
    expect(chosenApproval(card("approval", {}))).toBeNull();
    expect(chosenApproval(card("approval", { state: "allowed" }))).toBe("allow");
    expect(chosenApproval(card("approval", { state: "denied" }))).toBe("deny");
  });

  it("offers Always allow only on a card that can be always allowed", () => {
    const tool = card("approval", { canAlwaysAllow: true });

    expect(allowChoice(tool)).toEqual({ answer: "always_allow", label: "Always allow" });
    expect(allowChoice(card("approval", {}))).toEqual({ answer: "allow", label: "Allow" });
    expect(allowChoice(card("approval", { proposal: true })).label).toBe("Yes");
    expect(alwaysAllowNote(tool)).toContain("every later use");
    expect(alwaysAllowNote(card("approval", {}))).toBeUndefined();
  });

  it("says when a tool was always allowed", () => {
    const settled = card("approval", {
      state: "allowed",
      canAlwaysAllow: true,
      alwaysAllowed: true,
    });

    expect(approvalCardStatus(settled)?.text).toBe("Always allowed");
    expect(alwaysAllowNote(settled)).toBeUndefined();
  });

  it("says how an approval was settled", () => {
    expect(approvalCardStatus(card("approval", {}))).toBeNull();
    expect(approvalCardStatus(card("approval", { state: "allowed" }))?.text).toBe("Allowed");
    expect(approvalCardStatus(card("approval", { state: "denied" }))?.text).toBe("Denied");
  });

  it("says a thread proposal was started once the user says yes", () => {
    const status = approvalCardStatus(card("approval", { state: "allowed", proposal: true }));
    expect(status).toEqual({ kind: "positive", text: "Started" });
  });

  it("shows a thread proposal as skipped when the user wrote a message instead", () => {
    const status = approvalCardStatus(card("approval", { state: "skipped", proposal: true }));
    expect(status).toEqual({ kind: "negative", text: "Skipped" });
  });

  it("keeps the answer of a settled question", () => {
    const choices = ["Team", "Solo"];
    expect(questionCardStatus(card("question", { choices }))).toBeNull();
    expect(
      questionCardStatus(card("question", { choices, state: "answered", answer: "Team" })),
    ).toEqual({
      kind: "answered",
      text: "Team",
    });
  });

  it("shows a question as skipped when the user wrote a message instead", () => {
    const status = questionCardStatus(card("question", { state: "skipped" }));
    expect(status).toEqual({ kind: "negative", text: "Skipped" });
  });
});

describe("connectionCardStatus", () => {
  it("has no settled line while the card waits", () => {
    expect(connectionCardStatus("pending")).toBeNull();
  });

  it("shows connected and dismissed cards plainly", () => {
    expect(connectionCardStatus("connected")).toEqual({ kind: "positive", text: "Connected" });
    expect(connectionCardStatus("dismissed")).toEqual({ kind: "negative", text: "Not now" });
  });
});

describe("signInCardStatus", () => {
  it("shows a finished sign-in as signed in", () => {
    expect(signInCardStatus("done")).toEqual({ kind: "positive", text: "Signed in" });
  });

  it("shows a skipped sign-in as skipped", () => {
    expect(signInCardStatus("skipped")).toEqual({ kind: "negative", text: "Skipped" });
  });
});

describe("computer card status", () => {
  const base = {
    requestId: "r1",
    botId: "bot1",
    action: "create",
    computer: "builds",
    state: "pending",
    progress: "",
    error: "",
  };

  it("shows nothing while the user has not answered", () => {
    expect(computerCardStatus(base)).toBeNull();
  });

  it("shows each step while the change runs", () => {
    expect(
      computerCardStatus({ ...base, state: "working", progress: "Pulling computer image…" }),
    ).toEqual({
      kind: "answered",
      text: "Pulling computer image…",
    });
  });

  it("ends with done or the error", () => {
    expect(computerCardStatus({ ...base, state: "done" })?.text).toBe("Done");
    expect(computerCardStatus({ ...base, state: "failed", error: "vps-1 is offline" })?.text).toBe(
      "Failed: vps-1 is offline",
    );
  });
});

describe("secret card status", () => {
  const base = {
    botId: "bot",
    action: "use",
    secret: "github",
    kind: "use",
    secretKind: "secret",
    site: "",
    fields: [],
  };

  it("shows nothing while the card waits", () => {
    expect(secretCardStatus({ ...base, state: "pending" })).toBeNull();
  });

  it("says a rejected use was rejected and a rejected form was closed", () => {
    expect(secretCardStatus({ ...base, state: "rejected" })?.text).toBe("Rejected");
    expect(secretCardStatus({ ...base, action: "save", state: "rejected" })?.text).toBe("Closed");
  });

  it("says approved or saved once settled", () => {
    expect(secretCardStatus({ ...base, state: "approved" })?.text).toBe("Approved");
    expect(secretCardStatus({ ...base, action: "save", state: "saved" })?.text).toBe("Saved");
  });
});
