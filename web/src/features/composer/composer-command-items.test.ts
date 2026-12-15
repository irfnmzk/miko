import { describe, expect, it } from "vite-plus/test";

import { slashCommandItems } from "~/features/composer/composer-command-items";

describe("slashCommandItems", () => {
  const commands = [
    { name: "compact", description: "Summarize the conversation to free up context" },
    { name: "clear", description: "Start over" },
  ];

  it("lists every command for an empty query", () => {
    expect(slashCommandItems(commands, "").map((item) => item.label)).toEqual([
      "/clear",
      "/compact",
    ]);
  });

  it("matches a command by name before its description", () => {
    expect(slashCommandItems(commands, "comp").map((item) => item.id)).toEqual([
      "slash-command:compact",
    ]);
    expect(slashCommandItems(commands, "summarize").map((item) => item.id)).toEqual([
      "slash-command:compact",
    ]);
  });
});
