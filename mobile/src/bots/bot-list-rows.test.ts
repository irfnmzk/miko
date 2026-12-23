import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";

import { botListRows, workspaceStatus } from "@/bots/bot-list-rows";
import { emptyWorkspace } from "@/live/live-store";

function bot(id: string, lastReplyAt: string) {
  return botFixture({ id, name: id, lastReplyAt, updatedAt: lastReplyAt });
}

describe("botListRows", () => {
  it("puts each workspace's bots under its name, newest reply first", () => {
    const rows = botListRows(
      [
        { server: "http://a", name: "a" },
        { server: "http://b", name: "b" },
      ],
      {
        "http://a": {
          ...emptyWorkspace,
          connected: true,
          bots: [bot("old", "1"), bot("new", "2")],
        },
        "http://b": { ...emptyWorkspace, connected: true, bots: [bot("solo", "1")] },
      },
    );
    expect(rows.map((row) => (row.kind === "bot" ? row.bot.id : row.name))).toEqual([
      "a",
      "new",
      "old",
      "b",
      "solo",
    ]);
  });

  it("shows a workspace that hasn't answered yet as connecting", () => {
    expect(workspaceStatus(undefined)).toBe("Connecting…");
  });

  it("shows a dropped workspace as reconnecting", () => {
    expect(workspaceStatus(emptyWorkspace)).toBe("Reconnecting…");
  });
});
