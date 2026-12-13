import { describe, expect, it } from "vite-plus/test";

import { clampToBounds, draggedWidth } from "~/lib/resize-drag";

describe("resize drag", () => {
  it("grows a panel resized from its left edge when the pointer moves left", () => {
    expect(draggedWidth(500, 1000, 900, "left")).toBe(600);
    expect(draggedWidth(500, 1000, 1100, "left")).toBe(400);
  });

  it("grows a panel resized from its right edge when the pointer moves right", () => {
    expect(draggedWidth(300, 300, 350, "right")).toBe(350);
  });

  it("keeps the width within its bounds", () => {
    expect(clampToBounds(100, { min: 160, max: 560 })).toBe(160);
    expect(clampToBounds(900, { min: 160, max: 560 })).toBe(560);
  });
});
