import { describe, expect, it } from "vite-plus/test";

import { mentionParts } from "~/features/groups/mention-parts";

const members = [
  { botId: "w", name: "Writer", description: "" },
  { botId: "p", name: "Pricing Bot", description: "" },
];

describe("mentionParts", () => {
  it("marks member names and everyone, keeping the typed spelling", () => {
    expect(mentionParts("hey @writer and @Pricing Bot, @everyone too", members)).toEqual([
      { kind: "text", start: 0, text: "hey " },
      { kind: "mention", start: 4, botId: "w", name: "writer" },
      { kind: "text", start: 11, text: " and " },
      { kind: "mention", start: 16, botId: "p", name: "Pricing Bot" },
      { kind: "text", start: 28, text: ", " },
      { kind: "mention", start: 30, botId: "", name: "everyone" },
      { kind: "text", start: 39, text: " too" },
    ]);
  });

  it("ignores emails, longer words and chats without members", () => {
    expect(mentionParts("mail me@writer.dev or @writers", members)).toEqual([
      { kind: "text", start: 0, text: "mail me@writer.dev or @writers" },
    ]);
    expect(mentionParts("@writer", [])).toEqual([{ kind: "text", start: 0, text: "@writer" }]);
  });
});
