import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import { ItemMessage } from "~/api/types";
import { buildTimelineRows } from "~/features/chat/timeline-rows";

const prompt: Item = {
  id: "prompt",
  sessionId: "session",
  kind: ItemMessage,
  role: "user",
  text: "Run the tests",
  createdAt: "2026-12-25T10:00:00Z",
  updatedAt: "2026-12-25T10:00:00Z",
};

function replying(showActivity: boolean, running: boolean, computerStep: string) {
  const rows = buildTimelineRows({
    items: [prompt],
    running,
    error: null,
    expandedIds: new Set(),
    showActivity,
    computerStep,
  });
  return rows.find((row) => row.kind === "replying");
}

describe("a waking computer in the chat", () => {
  it("shows the wake step while the bot waits for its computer", () => {
    for (const showActivity of [true, false]) {
      const row = replying(showActivity, true, "Starting a new Kiro sandbox…");
      expect(row).toMatchObject({ activity: "Starting a new Kiro sandbox" });
    }
  });

  it("shows nothing extra once the turn is over or the computer is awake", () => {
    expect(replying(true, false, "Starting Docker…")).toBeUndefined();
    expect(replying(true, true, "")).toBeUndefined();
  });
});
