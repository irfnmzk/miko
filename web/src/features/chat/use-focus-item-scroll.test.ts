import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";
import { nextFocusItemAction } from "~/features/chat/use-focus-item-scroll";

function item(id: string, kind: string, patch: Partial<Item> = {}): Item {
  return {
    id,
    sessionId: "session",
    kind,
    role: "",
    text: "",
    createdAt: "2026-12-25T00:00:00Z",
    updatedAt: "2026-12-25T00:00:00Z",
    ...patch,
  };
}

function rows(items: Item[], expandedIds: ReadonlySet<string> = new Set()) {
  return buildTimelineRows({
    items,
    running: false,
    error: null,
    expandedIds,
    showActivity: true,
  });
}

describe("focused item scrolling", () => {
  it("loads a missing item only once while rows keep changing", () => {
    const timeline = rows([item("prompt", "message", { role: "user" })]);
    const first = nextFocusItemAction(timeline, "session", "missing", null);

    expect(first).toEqual({ kind: "load", key: '["session","missing"]' });
    expect(
      nextFocusItemAction([...timeline], "session", "missing", {
        key: first.kind === "load" ? first.key : "",
        complete: false,
      }),
    ).toEqual({ kind: "wait" });
    expect(
      nextFocusItemAction([...timeline], "session", "missing", {
        key: first.kind === "load" ? first.key : "",
        complete: true,
      }),
    ).toEqual({ kind: "clear" });
  });

  it("expands a collapsed turn before scrolling to its item", () => {
    const prompt = item("prompt", "message", { role: "user" });
    const thought = item("thought", "thought");
    const conversation = [prompt, thought, item("reply", "message", { role: "assistant" })];
    const collapsed = rows(conversation);

    expect(nextFocusItemAction(collapsed, "session", thought.id, null)).toEqual({
      kind: "expand",
      id: `turn-fold:${prompt.id}`,
    });

    const expanded = rows(conversation, new Set([`turn-fold:${prompt.id}`]));
    const action = nextFocusItemAction(expanded, "session", thought.id, null);
    expect(action.kind).toBe("scroll");
    expect(action.kind === "scroll" ? expanded[action.index]?.kind : "").toBe("work");
  });

  it("starts a new load when the focus request changes", () => {
    const timeline = rows([item("prompt", "message", { role: "user" })]);
    const previous = { key: '["other-session","target"]', complete: false };

    expect(nextFocusItemAction(timeline, "session", "target", previous)).toEqual({
      kind: "load",
      key: '["session","target"]',
    });
  });
});
