import { describe, expect, it } from "vite-plus/test";

import type { Section } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { buildChatList, chatEntries } from "~/features/chats/chat-list";
import {
  botsAfterOrder,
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
