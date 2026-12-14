import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { withTimeMarkers } from "~/features/chat/time-markers";
import type { TimelineRow } from "~/features/chat/timeline-rows";

function message(id: string, moment: Date): TimelineRow {
  const time = moment.toISOString();
  const item: Item = {
    id,
    sessionId: "s",
    kind: "message",
    role: "user",
    text: "",
    createdAt: time,
    updatedAt: time,
  };
  return { kind: "user", id, item };
}

describe("withTimeMarkers", () => {
  it("marks the first message, a new day and a pause of half an hour", () => {
    const rows = [
      message("a", new Date(2026, 11, 13, 22, 0)),
      message("b", new Date(2026, 11, 13, 22, 10)),
      message("c", new Date(2026, 11, 13, 22, 40)),
      message("d", new Date(2026, 11, 14, 0, 5)),
    ];
    expect(withTimeMarkers(rows).map((row) => row.id)).toEqual([
      "time:a",
      "a",
      "b",
      "time:c",
      "c",
      "time:d",
      "d",
    ]);
  });

  it("adds no marker for rows without a time", () => {
    const working: TimelineRow = { kind: "working", id: "working", startedAt: "" };
    expect(withTimeMarkers([working])).toEqual([working]);
  });
});
