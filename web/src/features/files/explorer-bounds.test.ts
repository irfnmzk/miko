import { describe, expect, it } from "vite-plus/test";

import { explorerMaxWidthFor, explorerWidthForKey } from "~/features/files/explorer-bounds";

describe("explorer bounds", () => {
  it("keeps room for the file beside the tree", () => {
    expect(explorerMaxWidthFor(960)).toBe(560);
    expect(explorerMaxWidthFor(600)).toBe(344);
    expect(explorerMaxWidthFor(300)).toBe(160);
  });

  it("widens with the left arrow, since the tree is resized from its left edge", () => {
    const bounds = { min: 160, max: 560 };
    expect(explorerWidthForKey("ArrowLeft", 256, bounds)).toBe(272);
    expect(explorerWidthForKey("ArrowRight", 256, bounds)).toBe(240);
    expect(explorerWidthForKey("Home", 256, bounds)).toBe(160);
    expect(explorerWidthForKey("End", 256, bounds)).toBe(560);
    expect(explorerWidthForKey("a", 256, bounds)).toBeNull();
  });
});
