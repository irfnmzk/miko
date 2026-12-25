import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { otherGroupId, pinnedGroupId, sectionGroupId } from "~/features/chats/chat-order";

import { ownChatList } from "@/bots/bot-list-rows";
import { moveActions, orderAfterAction, orderAtPlace } from "@/bots/bot-order";
import { emptyWorkspace } from "@/live/live-store";

const website = sectionGroupId("website");

const list = ownChatList({
  ...emptyWorkspace,
  myId: "me",
  bots: [
    botFixture({ id: "alpha", position: 0 }),
    botFixture({ id: "beta", position: 1 }),
    botFixture({ id: "gamma", position: 2 }),
    botFixture({ id: "docs", position: 0, sectionId: "website" }),
  ],
  sections: [{ id: "website", name: "Website", createdAt: "2026-12-01T00:00:00Z" }],
});

describe("orderAtPlace", () => {
  it("moves a bot within its group", () => {
    expect(orderAtPlace(list, "alpha", { groupId: otherGroupId, index: 1 })).toEqual({
      pinned: false,
      sectionId: "",
      botIds: ["beta", "alpha", "gamma"],
    });
  });

  it("moves a bot into a section", () => {
    expect(orderAtPlace(list, "beta", { groupId: website, index: 0 })).toEqual({
      pinned: false,
      sectionId: "website",
      botIds: ["beta", "docs"],
    });
  });

  it("saves nothing when the bot lands where it was", () => {
    expect(orderAtPlace(list, "beta", { groupId: otherGroupId, index: 1 })).toBeNull();
  });

  it("saves nothing when the section is gone", () => {
    expect(orderAtPlace(list, "beta", { groupId: sectionGroupId("old"), index: 0 })).toBeNull();
  });
});

describe("moveActions", () => {
  it("offers only the moves a bot can make", () => {
    expect(moveActions(list, "alpha").map((action) => action.label)).toEqual([
      "Move down",
      "Move to Pinned",
      "Move to Website",
    ]);
    expect(moveActions(list, "docs").map((action) => action.label)).toEqual([
      "Move to Pinned",
      "Move to Other",
    ]);
  });

  it("moves a bot one place or to the end of a group", () => {
    expect(orderAfterAction(list, "gamma", "move-up")?.botIds).toEqual(["alpha", "gamma", "beta"]);
    expect(orderAfterAction(list, "alpha", "move-down")?.botIds).toEqual([
      "beta",
      "alpha",
      "gamma",
    ]);
    expect(orderAfterAction(list, "alpha", website)?.botIds).toEqual(["docs", "alpha"]);
    expect(orderAfterAction(list, "alpha", pinnedGroupId)?.pinned).toBe(true);
  });
});
