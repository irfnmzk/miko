import { describe, expect, it } from "vite-plus/test";

import type { Bot } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import { type BotListRow, botListRows, workspaceStatus } from "@/bots/bot-list-rows";
import { emptyWorkspace, type LiveWorkspace } from "@/live/live-store";

function bot(id: string, patch: Partial<Bot> = {}) {
  return botFixture({ id, name: id, ownerId: "me", ...patch });
}

function live(bots: Bot[], patch: Partial<LiveWorkspace> = {}): LiveWorkspace {
  return { ...emptyWorkspace, connected: true, myId: "me", bots, ...patch };
}

function labels(rows: BotListRow[]): string[] {
  return rows.map((row) => {
    if (row.kind === "bot") return row.bot.id;
    if (row.kind === "heading") return `# ${row.label}`;
    if (row.kind === "empty") return "(empty)";
    return row.name;
  });
}

describe("botListRows", () => {
  it("keeps each workspace's saved order, whatever replied last", () => {
    const rows = botListRows(
      [
        { server: "http://a", name: "a" },
        { server: "http://b", name: "b" },
      ],
      {
        "http://a": live([
          bot("second", { position: 1, lastReplyAt: "2026-12-24T00:00:00Z" }),
          bot("first", { position: 0 }),
        ]),
        "http://b": live([bot("solo")]),
      },
    );
    expect(labels(rows)).toEqual(["a", "first", "second", "b", "solo"]);
  });

  it("groups bots like the web: pinned, sections, other, then shared", () => {
    const rows = botListRows([{ server: "http://a", name: "a" }], {
      "http://a": live(
        [
          bot("loose"),
          bot("starred", { pinned: true }),
          bot("docs", { sectionId: "website" }),
          bot("hidden", { hidden: true }),
          bot("theirs", { ownerId: "rina", shared: true }),
        ],
        { sections: [{ id: "website", name: "Website", createdAt: "2026-12-01T00:00:00Z" }] },
      ),
    });
    expect(labels(rows)).toEqual([
      "a",
      "# Pinned",
      "starred",
      "# Website",
      "docs",
      "# Other",
      "loose",
      "# Shared with you",
      "theirs",
    ]);
  });

  it("shows an empty section, and an empty Other only while dragging there", () => {
    const workspaces = [{ server: "http://a", name: "a" }];
    const byServer = {
      "http://a": live([bot("starred", { pinned: true })], {
        sections: [{ id: "website", name: "Website", createdAt: "2026-12-01T00:00:00Z" }],
      }),
    };
    const shown = ["a", "# Pinned", "starred", "# Website", "(empty)"];
    expect(labels(botListRows(workspaces, byServer))).toEqual(shown);
    expect(labels(botListRows(workspaces, byServer, "http://b"))).toEqual(shown);
    expect(labels(botListRows(workspaces, byServer, "http://a"))).toEqual([
      ...shown,
      "# Other",
      "(empty)",
    ]);
  });

  it("shows a workspace that hasn't answered yet as connecting", () => {
    expect(workspaceStatus(undefined)).toBe("Connecting…");
  });

  it("shows a dropped workspace as reconnecting", () => {
    expect(workspaceStatus(emptyWorkspace)).toBe("Reconnecting…");
  });
});
