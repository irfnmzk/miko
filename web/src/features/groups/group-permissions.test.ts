import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import {
  canLeaveGroup,
  canRemoveBot,
  canRemovePerson,
  groupPeople,
  hasRoomForBots,
  peopleWithout,
  personNote,
} from "~/features/groups/group-permissions";
import { memberFixture } from "~/features/members/member-fixture";

const group = groupFixture({
  ownerId: "maker",
  botIds: ["mine", "theirs", "makers"],
  peopleIds: ["maker", "me", "rina"],
});
const mine = botFixture({ id: "mine", ownerId: "me" });
const theirs = botFixture({ id: "theirs", ownerId: "rina" });
const members = [
  memberFixture({ id: "maker", name: "Irfan" }),
  memberFixture({ id: "me", name: "Dewi" }),
  memberFixture({ id: "rina", name: "Rina" }),
];

describe("removing bots", () => {
  it("lets you take out your own bot", () => {
    expect(canRemoveBot(group, mine, "me")).toBe(true);
  });

  it("does not let you take out someone else's bot", () => {
    expect(canRemoveBot(group, theirs, "me")).toBe(false);
  });

  it("lets the group's maker take out any bot", () => {
    expect(canRemoveBot(group, theirs, "maker")).toBe(true);
  });

  it("lets the last bot leave a group with other people", () => {
    const lastBot = groupFixture({ ownerId: "me", botIds: ["mine"], peopleIds: ["me", "a"] });
    expect(canRemoveBot(lastBot, mine, "me")).toBe(true);
  });

  it("keeps two bots in a group with no other people", () => {
    const small = groupFixture({ ownerId: "me", botIds: ["mine", "other"], peopleIds: ["me"] });
    expect(canRemoveBot(small, mine, "me")).toBe(false);
  });
});

describe("people in a group", () => {
  it("lets only the maker remove people, and never themselves", () => {
    expect(canRemovePerson(group, "rina", "maker")).toBe(true);
    expect(canRemovePerson(group, "maker", "maker")).toBe(false);
    expect(canRemovePerson(group, "rina", "me")).toBe(false);
  });

  it("lets everyone but the maker leave", () => {
    expect(canLeaveGroup(group, "me")).toBe(true);
    expect(canLeaveGroup(group, "maker")).toBe(false);
  });

  it("sends everyone else when you leave", () => {
    expect(peopleWithout(group, "me")).toEqual(["maker", "rina"]);
  });

  it("marks you and the person who made the group", () => {
    const people = groupPeople(group, members, "me");
    expect(people.map(personNote)).toEqual(["Made the group", "You", ""]);
    expect(people.map((person) => person.name)).toEqual(["Irfan", "Dewi", "Rina"]);
  });
});

describe("bots in a group", () => {
  it("has room for up to ten bots", () => {
    expect(hasRoomForBots(group)).toBe(true);
    const full = groupFixture({ botIds: Array.from({ length: 10 }, (_, index) => `${index}`) });
    expect(hasRoomForBots(full)).toBe(false);
  });
});
