import { beforeEach, describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";

import {
  appendItemPage,
  appendItemText,
  captureItemPageRequest,
  captureItemRefreshRequest,
  liveOf,
  prependItemPage,
  refreshItemPage,
  replaceItemPage,
  resetLive,
  updateItem,
  upsertItem,
  useLiveStore,
} from "@/live/live-store";

function item(id: string, text = "hi"): Item {
  return {
    id,
    sessionId: "chat",
    kind: "message",
    role: "assistant",
    text,
    createdAt: "2026-12-25T00:00:00Z",
    updatedAt: "2026-12-25T00:00:00Z",
  };
}

function itemIds() {
  return liveOf("server").itemsBySession.chat?.map((known) => known.id);
}

describe("mobile chat pages", () => {
  beforeEach(() => {
    useLiveStore.setState({ byServer: {} });
    resetLive("server");
  });

  it("keeps fully loaded history after reconnecting", () => {
    replaceItemPage("server", "chat", {
      items: [item("third"), item("fourth", "old")],
      hasOlder: true,
      hasNewer: false,
    });
    prependItemPage("server", "chat", "third", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: true,
    });

    refreshItemPage("server", "chat", {
      items: [item("fourth", "fresh"), item("fifth")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second", "third", "fourth", "fifth"]);
    expect(liveOf("server").itemsBySession.chat?.[3]?.text).toBe("fresh");
    expect(liveOf("server").itemPagesBySession.chat).toEqual({
      hasOlder: false,
      hasNewer: false,
    });
  });

  it("merges a latest refresh before a shorter focused tail", () => {
    replaceItemPage("server", "chat", {
      items: [item("900"), item("1000")],
      hasOlder: true,
      hasNewer: false,
    });

    refreshItemPage("server", "chat", {
      items: [item("800"), item("900"), item("1000")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["800", "900", "1000"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(false);
  });

  it("preserves item updates and deltas received during reconnect refresh", () => {
    replaceItemPage("server", "chat", {
      items: [item("third"), item("fourth", "old")],
      hasOlder: true,
      hasNewer: false,
    });
    const request = captureItemPageRequest("server", "chat");
    upsertItem("server", item("fourth", "live"));
    appendItemText("server", "chat", "fourth", " delta");

    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("third"), item("fourth", "stale"), item("fifth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["third", "fourth", "fifth"]);
    expect(liveOf("server").itemsBySession.chat?.[1]?.text).toBe("live delta");
    updateItem("server", item("fourth", "live delta"));
  });

  it("uses the forward page over an older pending snapshot", () => {
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: false,
    });
    refreshItemPage("server", "chat", {
      items: [item("third", "stale")],
      hasOlder: true,
      hasNewer: false,
    });

    appendItemPage("server", "chat", "second", {
      items: [item("third", "fresh")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second", "third"]);
    expect(liveOf("server").itemsBySession.chat?.[2]?.text).toBe("fresh");
  });

  it("marks a reconnect gap and fills it before pending live items", () => {
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: false,
    });
    refreshItemPage("server", "chat", {
      items: [item("fifth"), item("sixth")],
      hasOlder: true,
      hasNewer: false,
    });

    expect(itemIds()).toEqual(["first", "second"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(true);

    appendItemPage("server", "chat", "second", {
      items: [item("third"), item("fourth")],
      hasOlder: true,
      hasNewer: true,
    });
    const request = captureItemPageRequest("server", "chat");
    upsertItem("server", item("seventh"));
    appendItemPage(
      "server",
      "chat",
      "fourth",
      {
        items: [item("fifth"), item("sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["first", "second", "third", "fourth", "fifth", "sixth", "seventh"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(false);
  });

  it("keeps a live update after another HTTP page replaces its object", () => {
    replaceItemPage("server", "chat", {
      items: [item("generation", "old")],
      hasOlder: false,
      hasNewer: false,
    });
    const olderRequest = captureItemPageRequest("server", "chat");
    upsertItem("server", item("generation", "live"));
    const refreshRequest = captureItemPageRequest("server", "chat");
    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("generation", "live")],
        hasOlder: false,
        hasNewer: false,
      },
      refreshRequest,
    );

    replaceItemPage(
      "server",
      "chat",
      {
        items: [item("generation", "stale")],
        hasOlder: false,
        hasNewer: false,
      },
      olderRequest,
    );

    expect(liveOf("server").itemsBySession.chat?.[0]?.text).toBe("live");
  });

  it("keeps the newest overlapping refresh regardless of response order", () => {
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: false,
    });
    const olderRequest = captureItemRefreshRequest("server", "chat");
    const newerRequest = captureItemRefreshRequest("server", "chat");

    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("first"), item("second")],
        hasOlder: false,
        hasNewer: false,
      },
      olderRequest,
    );
    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("second"), item("third")],
        hasOlder: true,
        hasNewer: false,
      },
      newerRequest,
    );

    expect(itemIds()).toEqual(["first", "second", "third"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(false);
  });

  it("does not let an older refresh close a newer reconnect gap", () => {
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: false,
    });
    const olderRequest = captureItemPageRequest("server", "chat");
    const newerRequest = captureItemPageRequest("server", "chat");
    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("fifth"), item("sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      newerRequest,
    );
    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("first"), item("second")],
        hasOlder: false,
        hasNewer: false,
      },
      olderRequest,
    );

    expect(itemIds()).toEqual(["first", "second"]);
    expect(liveOf("server").pendingNewerItemsBySession.chat?.map((known) => known.id)).toEqual([
      "fifth",
      "sixth",
    ]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(true);
  });

  it("keeps the request-start tail when reconnect reveals a gap", () => {
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: false,
    });
    const request = captureItemPageRequest("server", "chat");
    upsertItem("server", item("seventh"));

    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("fifth"), item("sixth")],
        hasOlder: true,
        hasNewer: false,
      },
      request,
    );

    expect(itemIds()).toEqual(["first", "second"]);
    expect(liveOf("server").pendingNewerItemsBySession.chat?.map((known) => known.id)).toEqual([
      "fifth",
      "sixth",
      "seventh",
    ]);
  });

  it("keeps unpersisted text deltas across later refreshes", () => {
    replaceItemPage("server", "chat", {
      items: [item("stream", "A")],
      hasOlder: false,
      hasNewer: false,
    });
    appendItemText("server", "chat", "stream", "B");
    const request = captureItemPageRequest("server", "chat");

    refreshItemPage(
      "server",
      "chat",
      {
        items: [item("stream", "A")],
        hasOlder: false,
        hasNewer: false,
      },
      request,
    );
    expect(liveOf("server").itemsBySession.chat?.[0]?.text).toBe("AB");

    updateItem("server", item("stream", "AB"));
    refreshItemPage("server", "chat", {
      items: [item("stream", "AB")],
      hasOlder: false,
      hasNewer: false,
    });
    expect(liveOf("server").itemsBySession.chat?.[0]?.text).toBe("AB");
  });

  it("applies deltas and updates that arrived before their page", () => {
    replaceItemPage("server", "chat", {
      items: [item("801"), item("802")],
      hasOlder: true,
      hasNewer: false,
    });
    updateItem("server", item("100", "updated"));
    appendItemText("server", "chat", "100", " delta");

    prependItemPage("server", "chat", "801", {
      items: [item("100", "stale")],
      hasOlder: false,
      hasNewer: true,
    });

    expect(itemIds()).toEqual(["100", "801", "802"]);
    expect(liveOf("server").itemsBySession.chat?.[0]?.text).toBe("updated delta");
  });

  it("derives the newer boundary from an overlapping page merge", () => {
    replaceItemPage("server", "chat", {
      items: [item("900"), item("1000")],
      hasOlder: true,
      hasNewer: false,
    });
    replaceItemPage("server", "chat", {
      items: [item("800"), item("900")],
      hasOlder: true,
      hasNewer: true,
    });
    upsertItem("server", item("1100"));

    expect(itemIds()).toEqual(["800", "900", "1000", "1100"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(false);
    expect(liveOf("server").pendingNewerItemsBySession.chat).toBeUndefined();
  });

  it("keeps a newer gap when an older around response is still applied", () => {
    replaceItemPage("server", "chat", {
      items: [item("801"), item("802")],
      hasOlder: true,
      hasNewer: false,
    });
    const staleRequest = captureItemPageRequest("server", "chat");
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: true,
    });

    replaceItemPage(
      "server",
      "chat",
      {
        items: [item("401"), item("402")],
        hasOlder: true,
        hasNewer: false,
      },
      staleRequest,
    );

    expect(itemIds()).toEqual(["401", "402"]);
    expect(liveOf("server").itemPagesBySession.chat?.hasNewer).toBe(true);
  });

  it("ignores an older response for a replaced window", () => {
    replaceItemPage("server", "chat", {
      items: [item("801"), item("802")],
      hasOlder: true,
      hasNewer: false,
    });
    replaceItemPage("server", "chat", {
      items: [item("first"), item("second")],
      hasOlder: false,
      hasNewer: true,
    });

    const applied = prependItemPage("server", "chat", "801", {
      items: [item("601"), item("602")],
      hasOlder: true,
      hasNewer: true,
    });

    expect(applied).toBe(false);
    expect(itemIds()).toEqual(["first", "second"]);
  });
});
