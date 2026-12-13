import { describe, expect, it } from "vite-plus/test";

import type { Item, ToolCall } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";

let nextSecond = 0;

function item(kind: string, patch: Partial<Item> = {}): Item {
  nextSecond += 1;
  const time = new Date(Date.UTC(2026, 0, 1, 0, 0, nextSecond)).toISOString();
  return {
    id: `item-${nextSecond}`,
    sessionId: "session",
    kind,
    role: "",
    text: "",
    createdAt: time,
    updatedAt: time,
    ...patch,
  };
}

function toolCall(status: string, kind = "execute"): ToolCall {
  return {
    id: "call",
    title: "Run tests",
    kind,
    status,
    input: "make test",
    output: "",
    diffs: [],
    locations: [],
  };
}

function rowKinds(items: Item[], running = false, expandedIds: ReadonlySet<string> = new Set()) {
  return buildTimelineRows({ items, running, error: null, expandedIds }).map((row) => row.kind);
}

describe("buildTimelineRows", () => {
  it("folds a finished turn's work behind the turn fold", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "done" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "assistant"]);
  });

  it("shows the folded work once the fold is expanded", () => {
    const prompt = item("message", { role: "user", text: "hi" });
    const items = [
      prompt,
      item("tool_call", { toolCall: toolCall("completed") }),
      item("message", { role: "assistant", text: "done" }),
    ];
    const expanded = new Set([`turn-fold:${prompt.id}`]);
    expect(rowKinds(items, false, expanded)).toEqual(["user", "turn-fold", "work", "assistant"]);
  });

  it("groups consecutive tool calls and thoughts into one work row while running", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("thought", { text: "planning" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("tool_call", { toolCall: toolCall("in_progress") }),
    ];
    const rows = buildTimelineRows({ items, running: true, error: null, expandedIds: new Set() });
    expect(rows.map((row) => row.kind)).toEqual(["user", "working", "work"]);
    const work = rows[2];
    expect(work?.kind === "work" ? work.activeEntryIds : []).toEqual([items[3]?.id]);
  });

  it("keeps failed tool calls, notices and errors outside the fold", () => {
    const items = [
      item("message", { role: "user", text: "hi" }),
      item("tool_call", { toolCall: toolCall("completed") }),
      item("tool_call", { toolCall: toolCall("failed") }),
      item("notice", { text: "Stopped." }),
      item("error", { text: "boom" }),
    ];
    expect(rowKinds(items)).toEqual(["user", "turn-fold", "work", "notice", "error"]);
  });
});
