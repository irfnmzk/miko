import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { samePageView, sameTimelineRow } from "~/features/chat/same-timeline-row";

function item(id: string, text: string): Item {
  return {
    id,
    sessionId: "s",
    kind: "message",
    role: "assistant",
    text,
    createdAt: "",
    updatedAt: "",
  };
}

describe("sameTimelineRow", () => {
  it("treats a rebuilt row showing the same message as the same", () => {
    const message = item("a", "hello");
    expect(
      sameTimelineRow(
        { kind: "assistant", id: "a", item: message, streaming: false },
        { kind: "assistant", id: "a", item: message, streaming: false },
      ),
    ).toBe(true);
  });

  it("sees a streamed message or a changed flag as different", () => {
    const message = item("a", "hello");
    const longer = { ...message, text: "hello there" };
    expect(
      sameTimelineRow(
        { kind: "assistant", id: "a", item: message, streaming: true },
        { kind: "assistant", id: "a", item: longer, streaming: true },
      ),
    ).toBe(false);
    expect(
      sameTimelineRow(
        { kind: "assistant", id: "a", item: message, streaming: true },
        { kind: "assistant", id: "a", item: message, streaming: false },
      ),
    ).toBe(false);
  });

  it("compares the lists in a work row entry by entry", () => {
    const entry = item("t", "");
    const row = {
      kind: "work" as const,
      id: "w",
      entries: [entry],
      activeEntryIds: ["t"],
      expanded: false,
    };
    expect(sameTimelineRow(row, { ...row, entries: [entry], activeEntryIds: ["t"] })).toBe(true);
    expect(sameTimelineRow(row, { ...row, entries: [entry, item("u", "")] })).toBe(false);
  });
});

describe("samePageView", () => {
  it("compares the version and which message last showed each page", () => {
    const view = { version: "1", latestItemOf: new Map([["a.md", "m1"]]) };
    expect(samePageView(view, { version: "1", latestItemOf: new Map([["a.md", "m1"]]) })).toBe(
      true,
    );
    expect(samePageView(view, { version: "2", latestItemOf: new Map([["a.md", "m1"]]) })).toBe(
      false,
    );
    expect(samePageView(view, { version: "1", latestItemOf: new Map([["a.md", "m2"]]) })).toBe(
      false,
    );
  });
});
