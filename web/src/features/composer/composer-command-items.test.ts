import { describe, expect, it } from "vite-plus/test";

import { pathCommandItems, slashCommandItems } from "~/features/composer/composer-command-items";

describe("pathCommandItems", () => {
  it("labels a file by its name and describes it by its folder", () => {
    const items = pathCommandItems(["web/src/main.tsx", "go.mod"], "main");
    expect(items).toEqual([
      {
        id: "path:web/src/main.tsx",
        type: "path",
        path: "web/src/main.tsx",
        label: "main.tsx",
        description: "web/src",
      },
    ]);
  });
});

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
