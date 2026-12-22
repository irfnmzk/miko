import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { pendingTakeoverOf, settledTakeoverLabel } from "~/features/computer/pending-takeover";

function takeover(id: string, state: string, sessionId = "session", botId = ""): Item {
  return {
    id,
    sessionId,
    kind: "takeover",
    role: "assistant",
    text: "Sign in",
    takeover: { state, botId },
    createdAt: `2026-01-01T00:00:0${id.charCodeAt(0) - 96}Z`,
    updatedAt: "2026-01-01T00:00:00Z",
  };
}

describe("pendingTakeoverOf", () => {
  const owner = { id: "bot", sessionId: "session" };

  it("finds the newest request still waiting for the user", () => {
    const items = [takeover("a", "pending"), takeover("b", "done"), takeover("c", "pending")];
    expect(pendingTakeoverOf({ session: items }, owner)?.id).toBe("c");
  });

  it("finds nothing once every request is answered", () => {
    const items = [takeover("a", "done"), takeover("b", "skipped")];
    expect(pendingTakeoverOf({ session: items }, owner)).toBeNull();
  });

  it("finds the bot's request in a bot chat but not another bot's", () => {
    const session = [
      takeover("a", "pending", "group", "bot"),
      takeover("b", "pending", "group", "other"),
    ];
    expect(pendingTakeoverOf({ session }, owner)?.id).toBe("a");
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
