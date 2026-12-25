import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { CardPending } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";

import { type ChatRow, groupFoldedRows, withoutFolds } from "@/chat/chat-rows";

function item(id: string, change: Partial<Item>): Item {
  return {
    id,
    sessionId: "chat-1",
    kind: "message",
    role: "assistant",
    text: id,
    createdAt: "2026-12-24T00:00:00Z",
    updatedAt: "2026-12-24T00:00:10Z",
    ...change,
  };
}

function step(id: string, status = "completed"): Item {
  return item(id, {
    kind: "tool_call",
    toolCall: {
      id,
      title: "",
      kind: "execute",
      status,
      input: "ls",
      output: "",
      diffs: [],
      locations: [],
    },
  });
}

const prompt = item("prompt", { role: "user" });
const foldId = "turn-fold:prompt";

function chatRows(items: Item[], expandedIds: ReadonlySet<string>): ChatRow[] {
  const input = { items, running: false, error: null, showActivity: true };
  return groupFoldedRows(
    buildTimelineRows({ ...input, expandedIds }),
    buildTimelineRows({ ...input, expandedIds: withoutFolds(expandedIds) }),
  );
}

function layout(rows: ChatRow[]): [string, string[]][] {
  return rows.map((row) => [row.id, row.steps.map((inner) => inner.id)]);
}

describe("chat rows", () => {
  it("keeps an open turn's hidden steps inside its fold row", () => {
    const rows = chatRows([prompt, step("s1"), item("reply", {})], new Set([foldId]));
    expect(layout(rows)).toEqual([
      ["prompt", []],
      [foldId, ["work:s1"]],
      ["reply", []],
    ]);
  });

  it("adds no list rows when messages come between the steps", () => {
    const items = [prompt, step("s1"), item("note", {}), step("s2"), item("reply", {})];
    const open = chatRows(items, new Set([foldId]));
    const closed = chatRows(items, new Set());
    expect(open.map((row) => row.id)).toEqual(closed.map((row) => row.id));
    expect(layout(open)).toEqual([
      ["prompt", []],
      [foldId, ["work:s1"]],
      ["note", ["work:s2"]],
      ["reply", []],
    ]);
  });

  it("adds no list rows when the first step failed", () => {
    const items = [prompt, step("s1", "failed"), step("s2"), item("reply", {})];
    const open = chatRows(items, new Set([foldId]));
    const closed = chatRows(items, new Set());
    expect(open.map((row) => row.id)).toEqual(closed.map((row) => row.id));
  });

  it("keeps no steps in rows while folds are closed", () => {
    const rows = chatRows([prompt, step("s1"), item("reply", {})], new Set());
    expect(rows.every((row) => row.steps.length === 0)).toBe(true);
  });

  it("keeps MCP approval cards visible when activity is hidden", () => {
    const approval = item("approval", {
      kind: "approval",
      card: { state: CardPending, choices: [], answer: "", botId: "bot-1" },
    });
    const rows = buildTimelineRows({
      items: [approval],
      running: false,
      error: null,
      expandedIds: new Set(),
      showActivity: false,
    });

    expect(rows).toMatchObject([{ kind: "card", id: "approval", item: approval }]);
  });

  it("drops only fold ids when building the closed rows", () => {
    expect([...withoutFolds(new Set([foldId, "w1"]))]).toEqual(["w1"]);
  });
});
