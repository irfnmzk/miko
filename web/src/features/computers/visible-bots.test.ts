import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { visibleBots } from "~/features/computers/visible-bots";

function bots(count: number) {
  return Array.from({ length: count }, (_, index) => botFixture({ id: `bot${index}` }));
}

describe("bots shown on a computer", () => {
  it("shows every bot when there are five or fewer", () => {
    expect(visibleBots(bots(5), false)).toMatchObject({ hidden: 0 });
    expect(visibleBots(bots(5), false).shown).toHaveLength(5);
  });

  it("shows the first five and counts the rest", () => {
    const visible = visibleBots(bots(100), false);
    expect(visible.shown).toHaveLength(5);
    expect(visible.hidden).toBe(95);
  });

  it("shows them all once expanded", () => {
    expect(visibleBots(bots(100), true)).toMatchObject({ hidden: 0 });
    expect(visibleBots(bots(100), true).shown).toHaveLength(100);
  });
});
