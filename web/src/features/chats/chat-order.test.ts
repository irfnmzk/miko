import { describe, expect, it } from "vite-plus/test";

import type { Section } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { buildChatList, chatEntries } from "~/features/chats/chat-list";
import {
  botsAfterOrder,
  listAfterMove,
  orderAfterDrag,
  orderAfterDrop,
  otherGroupId,
  pinnedGroupId,
  sectionGroupId,
} from "~/features/chats/chat-order";

const website: Section = { id: "website", name: "Website", createdAt: "2026-12-01T00:00:00Z" };

function listOf(bots: ReturnType<typeof botFixture>[]) {
  return buildChatList(chatEntries(bots), [website], bots, { query: "", tag: "" });
}

const alpha = botFixture({ id: "alpha", position: 0 });
const beta = botFixture({ id: "beta", position: 1 });
const gamma = botFixture({ id: "gamma", position: 2 });
const docs = botFixture({ id: "docs", position: 0, sectionId: "website" });

describe("orderAfterDrop", () => {
  it("moves a bot down below the row it is dropped on", () => {
    const order = orderAfterDrop(listOf([alpha, beta, gamma]), "alpha", "beta");
    expect(order).toEqual({ pinned: false, sectionId: "", botIds: ["beta", "alpha", "gamma"] });
  });

  it("moves a bot up above the row it is dropped on", () => {
    const order = orderAfterDrop(listOf([alpha, beta, gamma]), "gamma", "alpha");
    expect(order?.botIds).toEqual(["gamma", "alpha", "beta"]);
  });

  it("moves a bot into a section above the row it is dropped on", () => {
    const order = orderAfterDrop(listOf([alpha, beta, docs]), "beta", "docs");
    expect(order).toEqual({ pinned: false, sectionId: "website", botIds: ["beta", "docs"] });
  });

  it("puts a bot dropped on a group at the end of that group", () => {
    const list = listOf([alpha, beta, docs]);
    expect(orderAfterDrop(list, "alpha", sectionGroupId("website"))?.botIds).toEqual([
      "docs",
      "alpha",
    ]);
    expect(orderAfterDrop(list, "alpha", pinnedGroupId)).toEqual({
      pinned: true,
      sectionId: "",
      botIds: ["alpha"],
    });
    expect(orderAfterDrop(list, "docs", otherGroupId)?.botIds).toEqual(["alpha", "beta", "docs"]);
  });

  it("does nothing when a bot is dropped on itself", () => {
    expect(orderAfterDrop(listOf([alpha, beta]), "alpha", "alpha")).toBeNull();
  });
});

describe("buildChatList", () => {
  it("keeps the saved order whatever replied last", () => {
    const replied = { ...gamma, lastReplyAt: "2026-12-24T00:00:00Z" };
    const list = listOf([replied, beta, alpha]);
    expect(list.other.map((entry) => entry.bot.id)).toEqual(["alpha", "beta", "gamma"]);
  });
});

describe("botsAfterOrder", () => {
  it("gives the ordered bots their new place and leaves the rest alone", () => {
    const moved = botsAfterOrder([alpha, beta, docs], {
      pinned: false,
      sectionId: "website",
      botIds: ["beta", "docs"],
    });
    expect(moved.map((bot) => [bot.id, bot.sectionId, bot.position])).toEqual([
      ["alpha", "", 0],
      ["beta", "website", 0],
      ["docs", "website", 1],
    ]);
  });
});

describe("listAfterMove", () => {
  it("moves a bot into another group above the row it is over", () => {
    const list = listAfterMove(listOf([alpha, beta, docs]), "beta", "docs", false);
    expect(list.sections[0]?.entries.map((entry) => entry.bot.id)).toEqual(["beta", "docs"]);
    expect(list.other.map((entry) => entry.bot.id)).toEqual(["alpha"]);
  });

  it("moves a bot below the row when the pointer is past its middle", () => {
    const list = listAfterMove(listOf([alpha, beta, docs]), "beta", "docs", true);
    expect(list.sections[0]?.entries.map((entry) => entry.bot.id)).toEqual(["docs", "beta"]);
  });

  it("moves a bot to the end of a group it is over", () => {
    const list = listAfterMove(listOf([alpha, docs]), "alpha", pinnedGroupId, false);
    expect(list.pinned.map((entry) => entry.bot.id)).toEqual(["alpha"]);
    expect(list.other).toEqual([]);
  });

  it("leaves the list alone while the bot stays in its own group", () => {
    const before = listOf([alpha, beta, gamma]);
    expect(listAfterMove(before, "alpha", "gamma", true)).toBe(before);
  });
});

describe("orderAfterDrag", () => {
  it("saves the group the bot was moved into during the drag", () => {
    const before = listOf([alpha, beta, docs]);
    const during = listAfterMove(before, "beta", "docs", true);
    expect(orderAfterDrag(before, during, "beta", "beta")).toEqual({
      pinned: false,
      sectionId: "website",
      botIds: ["docs", "beta"],
    });
  });

  it("reorders inside the group like a plain drop", () => {
    const list = listOf([alpha, beta, gamma]);
    expect(orderAfterDrag(list, list, "alpha", "gamma")?.botIds).toEqual([
      "beta",
      "gamma",
      "alpha",
    ]);
  });

  it("keeps the bot where it is when it is let go over its own group", () => {
    const before = listOf([alpha, docs]);
    const during = listAfterMove(before, "alpha", sectionGroupId("website"), false);
    expect(orderAfterDrag(before, during, "alpha", sectionGroupId("website"))?.botIds).toEqual([
      "docs",
      "alpha",
    ]);
  });

  it("saves nothing when the order did not change", () => {
    const list = listOf([alpha, beta]);
    expect(orderAfterDrag(list, list, "alpha", "alpha")).toBeNull();
  });
});
