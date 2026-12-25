import { beforeEach, describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import {
  appendItems,
  appendItemText,
  captureItemPageRequest,
  captureItemRefreshRequest,
  hasNewerItems,
  hasOlderItems,
  isItemPageLoaded,
  prependItems,
  refreshItemPage,
  replaceItems,
  updateItem,
  upsertItem,
  useSessionsStore,
} from "~/state/sessions-store";

function item(sessionId: string, id: string, text = "hi"): Item {
  return {
    id,
    sessionId,
    kind: "message",
    role: "assistant",
    text,
    createdAt: "2026-12-18T09:00:00Z",
    updatedAt: "2026-12-18T09:00:00Z",
  };
}

function itemIds(sessionId = "s1") {
  return useSessionsStore.getState().itemsBySession[sessionId]?.map((known) => known.id);
}

describe("paged chats", () => {
  beforeEach(() => {
    useSessionsStore.setState({
      itemsBySession: {},
      pendingNewerItemsBySession: {},
      itemPagesLoaded: {},
      itemPageRevisions: {},
      hasOlderItems: {},
      hasNewerItems: {},
      loadingOlderItems: {},
      loadingNewerItems: {},
    });
  });

  it("records both directions of the first loaded page", () => {
    upsertItem(item("s1", "live"));
    expect(isItemPageLoaded("s1")).toBe(false);

    replaceItems("s1", {
      items: [item("s1", "old"), item("s1", "live")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(isItemPageLoaded("s1")).toBe(true);
    expect(hasOlderItems("s1")).toBe(true);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("puts live items after the initial page response", () => {
    const request = captureItemPageRequest("s1");
    upsertItem(item("s1", "live"));

    refreshItemPage(
      "s1",
      {
        items: [item("s1", "older")],
        hasOlder: false,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["older", "live"]);
  });

  it("replaces a non-overlapping around window and fills forward without gaps", () => {
    replaceItems("s1", {
      items: [item("s1", "801"), item("s1", "802")],
      hasOlder: true,
      hasNewer: false,
    });
    replaceItems("s1", {
      items: [item("s1", "1"), item("s1", "2")],
      hasOlder: false,
      hasNewer: true,
    });
    appendItems("s1", "2", {
      items: [item("s1", "3"), item("s1", "4")],
      hasOlder: true,
      hasNewer: true,
    });
    appendItems("s1", "4", {
      items: [item("s1", "4"), item("s1", "5")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["1", "2", "3", "4", "5"]);
    expect(hasOlderItems("s1")).toBe(false);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("prepends older pages without changing the newer boundary", () => {
    replaceItems("s1", {
      items: [item("s1", "third"), item("s1", "fourth")],
      hasOlder: true,
      hasNewer: true,
    });

    prependItems("s1", "third", {
      items: [item("s1", "first"), item("s1", "second"), item("s1", "third")],
      hasOlder: false,
      hasNewer: true,
    });

    expect(itemIds()).toEqual(["first", "second", "third", "fourth"]);
    expect(hasOlderItems("s1")).toBe(false);
    expect(hasNewerItems("s1")).toBe(true);
  });

  it("refreshes an overlapping latest window without dropping loaded history", () => {
    replaceItems("s1", {
      items: [item("s1", "third"), item("s1", "fourth", "old")],
      hasOlder: true,
      hasNewer: false,
    });
    prependItems("s1", "third", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: true,
    });

    refreshItemPage("s1", {
      items: [item("s1", "fourth", "fresh"), item("s1", "fifth")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second", "third", "fourth", "fifth"]);
    expect(useSessionsStore.getState().itemsBySession.s1?.[3]?.text).toBe("fresh");
    expect(hasOlderItems("s1")).toBe(false);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("merges a latest refresh before a shorter focused tail", () => {
    replaceItems("s1", {
      items: [item("s1", "900"), item("s1", "1000")],
      hasOlder: true,
      hasNewer: false,
    });

    refreshItemPage("s1", {
      items: [item("s1", "800"), item("s1", "900"), item("s1", "1000")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["800", "900", "1000"]);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("preserves item updates and deltas received during a latest refresh", () => {
    replaceItems("s1", {
      items: [item("s1", "third"), item("s1", "fourth", "old")],
      hasOlder: true,
      hasNewer: false,
    });
    const request = captureItemPageRequest("s1");
    upsertItem(item("s1", "fourth", "live"));
    appendItemText("s1", "fourth", " delta");

    refreshItemPage(
      "s1",
      {
        items: [item("s1", "third"), item("s1", "fourth", "stale"), item("s1", "fifth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["third", "fourth", "fifth"]);
    expect(useSessionsStore.getState().itemsBySession.s1?.[1]?.text).toBe("live delta");
    updateItem(item("s1", "fourth", "live delta"));
  });

  it("keeps live arrivals while an around page is in flight", () => {
    replaceItems("s1", {
      items: [item("s1", "801"), item("s1", "802")],
      hasOlder: true,
      hasNewer: false,
    });
    const request = captureItemPageRequest("s1");
    upsertItem(item("s1", "803", "live"));

    replaceItems(
      "s1",
      {
        items: [item("s1", "1"), item("s1", "2")],
        hasOlder: false,
        hasNewer: true,
      },
      request,
    );

    expect(itemIds()).toEqual(["1", "2"]);
    expect(
      useSessionsStore.getState().pendingNewerItemsBySession.s1?.map((known) => known.id),
    ).toEqual(["803"]);

    appendItems("s1", "2", {
      items: [item("s1", "801"), item("s1", "802"), item("s1", "803", "live")],
      hasOlder: true,
      hasNewer: false,
    });
    expect(itemIds()).toEqual(["1", "2", "801", "802", "803"]);
  });

  it("uses the forward page over an older pending snapshot", () => {
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: false,
    });
    refreshItemPage("s1", {
      items: [item("s1", "third", "stale")],
      hasOlder: true,
      hasNewer: false,
    });

    appendItems("s1", "second", {
      items: [item("s1", "third", "fresh")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second", "third"]);
    expect(useSessionsStore.getState().itemsBySession.s1?.[2]?.text).toBe("fresh");
  });

  it("marks a reconnect gap and fills it before pending live items", () => {
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: false,
    });
    refreshItemPage("s1", {
      items: [item("s1", "fifth"), item("s1", "sixth")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second"]);
    expect(hasNewerItems("s1")).toBe(true);

    appendItems("s1", "second", {
      items: [item("s1", "third"), item("s1", "fourth")],
      hasOlder: true,
      hasNewer: true,
    });
    const request = captureItemPageRequest("s1");
    upsertItem(item("s1", "seventh"));
    appendItems(
      "s1",
      "fourth",
      {
        items: [item("s1", "fifth"), item("s1", "sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["first", "second", "third", "fourth", "fifth", "sixth", "seventh"]);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("keeps a live update after another HTTP page replaces its object", () => {
    replaceItems("s1", {
      items: [item("s1", "generation", "old")],
      hasOlder: false,
      hasNewer: false,
    });
    const aroundRequest = captureItemPageRequest("s1");
    upsertItem(item("s1", "generation", "live"));
    const refreshRequest = captureItemPageRequest("s1");
    refreshItemPage(
      "s1",
      {
        items: [item("s1", "generation", "live")],
        hasOlder: false,
        hasNewer: false,
      },
      refreshRequest,
    );

    replaceItems(
      "s1",
      {
        items: [item("s1", "generation", "stale")],
        hasOlder: false,
        hasNewer: false,
      },
      aroundRequest,
    );

    expect(useSessionsStore.getState().itemsBySession.s1?.[0]?.text).toBe("live");
  });

  it("keeps the newest overlapping refresh regardless of response order", () => {
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: false,
    });
    const olderRequest = captureItemRefreshRequest("s1");
    const newerRequest = captureItemRefreshRequest("s1");

    refreshItemPage(
      "s1",
      {
        items: [item("s1", "first"), item("s1", "second")],
        hasOlder: false,
        hasNewer: false,
      },
      olderRequest,
    );
    refreshItemPage(
      "s1",
      {
        items: [item("s1", "second"), item("s1", "third")],
        hasOlder: true,
        hasNewer: false,
      },
      newerRequest,
    );

    expect(itemIds()).toEqual(["first", "second", "third"]);
    expect(hasNewerItems("s1")).toBe(false);
  });

  it("does not let an older refresh close a newer reconnect gap", () => {
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: false,
    });
    const olderRequest = captureItemPageRequest("s1");
    const newerRequest = captureItemPageRequest("s1");
    refreshItemPage(
      "s1",
      {
        items: [item("s1", "fifth"), item("s1", "sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      newerRequest,
    );
    refreshItemPage(
      "s1",
      {
        items: [item("s1", "first"), item("s1", "second")],
        hasOlder: false,
        hasNewer: false,
      },
      olderRequest,
    );

    expect(itemIds()).toEqual(["first", "second"]);
    expect(
      useSessionsStore.getState().pendingNewerItemsBySession.s1?.map((known) => known.id),
    ).toEqual(["fifth", "sixth"]);
    expect(hasNewerItems("s1")).toBe(true);
  });

  it("keeps the request-start tail when reconnect reveals a gap", () => {
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: false,
    });
    const request = captureItemPageRequest("s1");
    upsertItem(item("s1", "seventh"));

    refreshItemPage(
      "s1",
      {
        items: [item("s1", "fifth"), item("s1", "sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["first", "second"]);
    expect(
      useSessionsStore.getState().pendingNewerItemsBySession.s1?.map((known) => known.id),
    ).toEqual(["fifth", "sixth", "seventh"]);
  });

  it("keeps unpersisted text deltas across later refreshes", () => {
    replaceItems("s1", {
      items: [item("s1", "stream", "A")],
      hasOlder: false,
      hasNewer: false,
    });
    appendItemText("s1", "stream", "B");
    const request = captureItemPageRequest("s1");

    refreshItemPage(
      "s1",
      {
        items: [item("s1", "stream", "A")],
        hasOlder: false,
        hasNewer: false,
      },
      request,
    );
    expect(useSessionsStore.getState().itemsBySession.s1?.[0]?.text).toBe("AB");

    updateItem(item("s1", "stream", "AB"));
    refreshItemPage("s1", {
      items: [item("s1", "stream", "AB")],
      hasOlder: false,
      hasNewer: false,
    });
    expect(useSessionsStore.getState().itemsBySession.s1?.[0]?.text).toBe("AB");
  });

  it("applies deltas and updates that arrived before their page", () => {
    replaceItems("s1", {
      items: [item("s1", "801"), item("s1", "802")],
      hasOlder: true,
      hasNewer: false,
    });
    updateItem(item("s1", "100", "updated"));
    appendItemText("s1", "100", " delta");

    prependItems("s1", "801", {
      items: [item("s1", "100", "stale")],
      hasOlder: false,
      hasNewer: true,
    });

    expect(itemIds()).toEqual(["100", "801", "802"]);
    expect(useSessionsStore.getState().itemsBySession.s1?.[0]?.text).toBe("updated delta");
  });

  it("derives the newer boundary from an overlapping around merge", () => {
    replaceItems("s1", {
      items: [item("s1", "900"), item("s1", "1000")],
      hasOlder: true,
      hasNewer: false,
    });
    replaceItems("s1", {
      items: [item("s1", "800"), item("s1", "900")],
      hasOlder: true,
      hasNewer: true,
    });
    upsertItem(item("s1", "1100"));

    expect(itemIds()).toEqual(["800", "900", "1000", "1100"]);
    expect(hasNewerItems("s1")).toBe(false);
    expect(useSessionsStore.getState().pendingNewerItemsBySession.s1).toBeUndefined();
  });

  it("keeps a newer gap when an older around response is still applied", () => {
    replaceItems("s1", {
      items: [item("s1", "801"), item("s1", "802")],
      hasOlder: true,
      hasNewer: false,
    });
    const staleRequest = captureItemPageRequest("s1");
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: true,
    });

    replaceItems(
      "s1",
      {
        items: [item("s1", "401"), item("s1", "402")],
        hasOlder: true,
        hasNewer: false,
      },
      staleRequest,
    );

    expect(itemIds()).toEqual(["401", "402"]);
    expect(hasNewerItems("s1")).toBe(true);
  });

  it("ignores an older response for a replaced window", () => {
    replaceItems("s1", {
      items: [item("s1", "801"), item("s1", "802")],
      hasOlder: true,
      hasNewer: false,
    });
    replaceItems("s1", {
      items: [item("s1", "first"), item("s1", "second")],
      hasOlder: false,
      hasNewer: true,
    });

    const applied = prependItems("s1", "801", {
      items: [item("s1", "601"), item("s1", "602")],
      hasOlder: true,
      hasNewer: true,
    });

    expect(applied).toBe(false);
    expect(itemIds()).toEqual(["first", "second"]);
  });
});
