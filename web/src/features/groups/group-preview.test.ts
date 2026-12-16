import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import { groupPreview } from "~/features/groups/group-preview";

const writer = botFixture({ id: "w", name: "Writer" });
const people = {
  myId: "irfan",
  members: [
    { id: "irfan", name: "Irfan", role: "owner" as const, me: true, createdAt: "" },
    { id: "rina", name: "Rina", role: "member" as const, me: false, createdAt: "" },
  ],
};

describe("groupPreview", () => {
  it("names who wrote the last message", () => {
    expect(
      groupPreview(groupFixture({ lastMessage: "**Done**", lastSpeakerId: "w" }), [writer], people),
    ).toBe("Writer: Done");
    expect(
      groupPreview(groupFixture({ lastMessage: "hello", lastPersonId: "irfan" }), [writer], people),
    ).toBe("You: hello");
  });

  it("names another person who wrote last", () => {
    expect(
      groupPreview(groupFixture({ lastMessage: "hi", lastPersonId: "rina" }), [writer], people),
    ).toBe("Rina: hi");
  });

  it("is empty for a group with no messages", () => {
    expect(groupPreview(groupFixture(), [writer], people)).toBe("");
  });
});
