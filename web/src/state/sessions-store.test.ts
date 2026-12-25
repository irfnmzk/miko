import { beforeEach, describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import {
  hasMoreItems,
  isItemPageLoaded,
  mergeItemsAround,
  prependItems,
  replaceItems,
  upsertItem,
  useSessionsStore,
} from "~/state/sessions-store";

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

describe("paged chats", () => {
  beforeEach(() => {
    useSessionsStore.setState({
      itemsBySession: {},
      itemPagesLoaded: {},
      hasMoreItems: {},
      loadingOlderItems: {},
    });
  });

  it("counts a chat as loaded after its first page arrives", () => {
    upsertItem(item("s1", "live"));
    expect(isItemPageLoaded("s1")).toBe(false);

    replaceItems("s1", { items: [item("s1", "old"), item("s1", "live")], hasMore: true });
    expect(isItemPageLoaded("s1")).toBe(true);
    expect(hasMoreItems("s1")).toBe(true);
  });

  it("keeps the newest and live items when loading around an older item", () => {
    replaceItems("s1", { items: [item("s1", "third"), item("s1", "fourth")], hasMore: true });
    upsertItem(item("s1", "fifth"));

    mergeItemsAround("s1", {
      items: [item("s1", "first"), item("s1", "second"), item("s1", "third")],
      hasMore: false,
    });

    expect(useSessionsStore.getState().itemsBySession.s1?.map((known) => known.id)).toEqual([
      "first",
      "second",
      "third",
      "fourth",
      "fifth",
    ]);
    expect(isItemPageLoaded("s1")).toBe(true);
    expect(hasMoreItems("s1")).toBe(false);
  });

  it("adds older pages before live items without duplicating them", () => {
    replaceItems("s1", { items: [item("s1", "third"), item("s1", "fourth")], hasMore: true });
    upsertItem(item("s1", "fifth"));

    prependItems("s1", {
      items: [item("s1", "first"), item("s1", "second"), item("s1", "third")],
      hasMore: false,
    });

    expect(useSessionsStore.getState().itemsBySession.s1?.map((known) => known.id)).toEqual([
      "first",
      "second",
      "third",
      "fourth",
      "fifth",
    ]);
    expect(hasMoreItems("s1")).toBe(false);
  });
});
