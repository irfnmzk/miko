import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { botMatchesSearch } from "~/features/groups/group-member-search";

describe("botMatchesSearch", () => {
  it("finds a bot by part of its name or its tag, ignoring case", () => {
    const scout = botFixture({ name: "Scout", label: "coding" });

    expect(botMatchesSearch(scout, "sco")).toBe(true);
    expect(botMatchesSearch(scout, "CODING")).toBe(true);
    expect(botMatchesSearch(scout, "writer")).toBe(false);
    expect(botMatchesSearch(scout, "  ")).toBe(true);
  });
});
