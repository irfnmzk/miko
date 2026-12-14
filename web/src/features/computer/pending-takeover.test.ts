import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { lastPendingTakeover, settledTakeoverLabel } from "~/features/computer/pending-takeover";

function takeover(id: string, state: string): Item {
  return {
    id,
    sessionId: "session",
    kind: "takeover",
    role: "assistant",
    text: "Sign in",
    takeover: { state },
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-01T00:00:00Z",
  };
}

describe("lastPendingTakeover", () => {
  it("finds the newest request still waiting for the user", () => {
    const items = [takeover("a", "pending"), takeover("b", "done"), takeover("c", "pending")];
    expect(lastPendingTakeover(items)?.id).toBe("c");
  });

  it("finds nothing once every request is answered", () => {
    expect(lastPendingTakeover([takeover("a", "done"), takeover("b", "skipped")])).toBeNull();
  });
});

describe("settledTakeoverLabel", () => {
  it("names each way a request can end", () => {
    expect(settledTakeoverLabel(takeover("a", "skipped"))).toBe("Skipped");
    expect(settledTakeoverLabel(takeover("b", "done"))).toBe("Done");
    expect(settledTakeoverLabel(takeover("c", "cancelled"))).toBe("Cancelled");
    expect(settledTakeoverLabel(takeover("d", "replaced"))).toBe("Replaced");
    expect(settledTakeoverLabel(takeover("e", "expired"))).toBe("Expired");
  });
});
