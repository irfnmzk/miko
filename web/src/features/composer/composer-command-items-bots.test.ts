import { describe, expect, it } from "vite-plus/test";

import { botCommandItems } from "~/features/composer/composer-command-items";

const targets = [
  { botId: "r", name: "Researcher", description: "Finds prices" },
  { botId: "w", name: "Writer", description: "Writes pages" },
];

describe("botCommandItems", () => {
  it("lists every member and everyone for an empty query", () => {
    expect(botCommandItems(targets, "").map((item) => item.label)).toEqual([
      "@Researcher",
      "@Writer",
      "@everyone",
    ]);
  });

  it("puts names that start with the query first", () => {
    expect(botCommandItems(targets, "wr").map((item) => item.label)).toEqual(["@Writer"]);
    expect(botCommandItems(targets, "e").map((item) => item.label)).toEqual([
      "@everyone",
      "@Researcher",
      "@Writer",
    ]);
  });
});
