import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import {
  groupActivity,
  groupIsBusy,
  matchesQuery,
  membersOf,
} from "~/features/groups/group-members";

const group = groupFixture({ id: "g1", name: "Launch", botIds: ["b", "a", "gone"] });

describe("membersOf", () => {
  it("keeps the group's order and skips bots that no longer exist", () => {
    const bots = [botFixture({ id: "a" }), botFixture({ id: "b" })];
    expect(membersOf(group, bots).map((member) => member.id)).toEqual(["b", "a"]);
  });
});

describe("groupIsBusy", () => {
  it("is busy only while a member works on this group", () => {
    const here = botFixture({ id: "a", running: true, workingIn: "g1" });
    const elsewhere = botFixture({ id: "a", running: true, workingIn: "other" });
    const ownChat = botFixture({ id: "a", running: true });
    expect(groupIsBusy(group, [here])).toBe(true);
    expect(groupIsBusy(group, [elsewhere])).toBe(false);
    expect(groupIsBusy(group, [ownChat])).toBe(false);
  });
});

describe("matchesQuery", () => {
  it("matches names ignoring case", () => {
    expect(matchesQuery(group, "laun")).toBe(true);
    expect(matchesQuery(group, "infra")).toBe(false);
  });
});

describe("groupActivity", () => {
  it("lists bots working here first-hand and bots whose message is waiting", () => {
    const working = botFixture({ id: "a", running: true, workingIn: "g1" });
    const waiting = botFixture({ id: "b", running: true, workingIn: "" });
    const idle = botFixture({ id: "c" });
    const busyGroup = groupFixture({ id: "g1", waitingBotIds: ["b"] });

    const lines = groupActivity(busyGroup, [working, waiting, idle]);

    expect(lines.map((line) => `${line.bot.id}:${line.state}`)).toEqual(["a:working", "b:waiting"]);
  });
});
