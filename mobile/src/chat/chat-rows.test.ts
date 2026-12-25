import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import type { TimelineRow } from "~/features/chat/timeline-rows";

import { groupFoldedRows, withoutFolds } from "@/chat/chat-rows";

const item: Item = {
  id: "item",
  sessionId: "chat-1",
  kind: "message",
  role: "assistant",
  text: "",
  createdAt: "2026-12-24T00:00:00Z",
  updatedAt: "2026-12-24T00:00:00Z",
};

function work(id: string): TimelineRow {
  return { kind: "work", id, entries: [], activeEntryIds: [], expanded: false };
}

describe("chat rows", () => {
  it("keeps an open turn's hidden steps inside its fold row", () => {
    const fold: TimelineRow = {
      kind: "turn-fold",
      id: "turn-fold:p1",
      durationMs: 1000,
      expanded: true,
    };
    const user: TimelineRow = { kind: "user", id: "p1", item };
    const reply: TimelineRow = { kind: "assistant", id: "a1", item };
    const expanded = [user, fold, work("w1"), work("w2"), reply];
    const collapsed = [user, { ...fold, expanded: false }, reply];

    const rows = groupFoldedRows(expanded, collapsed);

    expect(rows.map((row) => row.id)).toEqual(["p1", "turn-fold:p1", "a1"]);
    const group = rows[1];
    expect(group?.kind === "fold-group" ? group.rows.map((row) => row.id) : []).toEqual([
      "w1",
      "w2",
    ]);
  });

  it("leaves closed folds as they are", () => {
    const fold: TimelineRow = {
      kind: "turn-fold",
      id: "turn-fold:p1",
      durationMs: 1000,
      expanded: false,
    };
    expect(groupFoldedRows([fold, work("w1")], [fold, work("w1")])).toEqual([fold, work("w1")]);
  });

  it("drops only fold ids when building the closed rows", () => {
    expect([...withoutFolds(new Set(["turn-fold:p1", "w1"]))]).toEqual(["w1"]);
  });
});
