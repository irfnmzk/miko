import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { groupFixture } from "~/features/groups/group-fixture";
import { groupPreview } from "~/features/groups/group-preview";

const writer = botFixture({ id: "w", name: "Writer" });

describe("groupPreview", () => {
  it("names who wrote the last message", () => {
    expect(
      groupPreview(groupFixture({ lastMessage: "**Done**", lastSpeakerId: "w" }), [writer]),
    ).toBe("Writer: Done");
    expect(groupPreview(groupFixture({ lastMessage: "hello", lastSpeakerId: "" }), [writer])).toBe(
      "You: hello",
    );
  });

  it("is empty for a group with no messages", () => {
    expect(groupPreview(groupFixture(), [writer])).toBe("");
  });
});
