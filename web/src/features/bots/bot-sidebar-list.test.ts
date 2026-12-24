import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { firstBot, hiddenBots, sidebarBots } from "~/features/bots/bot-sidebar-list";

const older = botFixture({ id: "older", name: "Archivist", createdAt: "2026-01-01T00:00:00Z" });
const newer = botFixture({ id: "newer", name: "Reviewer", createdAt: "2026-02-01T00:00:00Z" });
const pinned = botFixture({
  id: "pinned",
  name: "Scout",
  pinned: true,
  createdAt: "2025-12-01T00:00:00Z",
});
const hidden = botFixture({ id: "hidden", name: "Ghost", hidden: true });

function ids(bots: { id: string }[]): string[] {
  return bots.map((bot) => bot.id);
}

describe("sidebarBots", () => {
  it("lists pinned bots first, then the rest newest first", () => {
    expect(ids(sidebarBots([older, pinned, newer], ""))).toEqual(["pinned", "newer", "older"]);
  });

  it("leaves hidden bots out", () => {
    expect(ids(sidebarBots([older, hidden], ""))).toEqual(["older"]);
  });

  it("filters by name ignoring case and surrounding spaces", () => {
    expect(ids(sidebarBots([older, newer, pinned], "  REV "))).toEqual(["newer"]);
  });

  it("keeps every visible bot for an empty query", () => {
    expect(sidebarBots([older, newer], "   ")).toHaveLength(2);
  });
});

describe("hiddenBots", () => {
  it("lists only hidden bots that match the query", () => {
    const quiet = botFixture({ id: "quiet", name: "Quiet", hidden: true });
    expect(ids(hiddenBots([older, hidden, quiet], "gho"))).toEqual(["hidden"]);
  });
});

describe("firstBot", () => {
  it("is the top of the sidebar: pinned first, then the saved order", () => {
    expect(firstBot([older, newer, pinned, hidden])?.id).toBe("pinned");
    expect(firstBot([older, newer])?.id).toBe("newer");
    expect(firstBot([{ ...older, position: -1 }, newer])?.id).toBe("older");
  });

  it("is nothing when every bot is hidden or there are none", () => {
    expect(firstBot([hidden])).toBeNull();
    expect(firstBot([])).toBeNull();
  });
});
