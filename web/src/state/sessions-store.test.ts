import { beforeEach, describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { isFullyLoaded, replaceItems, upsertItem, useSessionsStore } from "~/state/sessions-store";

function item(sessionId: string, id: string): Item {
  return {
    id,
    sessionId,
    kind: "message",
    role: "assistant",
    text: "hi",
    createdAt: "2026-12-18T09:00:00Z",
    updatedAt: "2026-12-18T09:00:00Z",
  };
}

describe("fully loaded chats", () => {
  beforeEach(() => {
    useSessionsStore.setState({ itemsBySession: {}, fullyLoaded: {} });
  });

  it("counts a chat as loaded only after its whole history arrived", () => {
    upsertItem(item("s1", "live"));
    expect(isFullyLoaded("s1")).toBe(false);

    replaceItems("s1", [item("s1", "old"), item("s1", "live")]);
    expect(isFullyLoaded("s1")).toBe(true);
  });
});
