import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { memberFixture } from "~/features/members/member-fixture";
import { botOwnerLabel, ownBots } from "~/features/members/own-bots";

const mine = botFixture({ id: "mine", ownerId: "me" });
const theirs = botFixture({ id: "theirs", ownerId: "rina" });
const members = [memberFixture({ id: "rina", name: "Rina" })];

describe("own bots", () => {
  it("keeps only the bots you own", () => {
    expect(ownBots([mine, theirs], "me")).toEqual([mine]);
  });

  it("labels other people's bots with their owner's name", () => {
    expect(botOwnerLabel(theirs, members, "me")).toBe("Rina's");
    expect(botOwnerLabel(mine, members, "me")).toBeNull();
  });
});
