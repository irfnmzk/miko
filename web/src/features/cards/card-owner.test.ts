import { describe, expect, it } from "vite-plus/test";

import { waitingForOwnerText } from "~/features/cards/card-owner";
import { memberFixture } from "~/features/members/member-fixture";

const members = [memberFixture({ id: "rina", name: "Rina" })];

describe("cards for someone else's bot", () => {
  it("waits for the bot's owner to answer", () => {
    expect(waitingForOwnerText("rina", "me", members)).toBe("Waiting for Rina.");
  });

  it("lets you answer cards for your own bots", () => {
    expect(waitingForOwnerText("me", "me", members)).toBeNull();
  });

  it("lets you answer when the bot's owner is not known", () => {
    expect(waitingForOwnerText("", "me", members)).toBeNull();
  });
});
