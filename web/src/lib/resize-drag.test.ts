import { describe, expect, it } from "vite-plus/test";

import { clampToBounds, draggedSize } from "~/lib/resize-drag";

describe("resize drag", () => {
  it("grows a panel resized from its left edge when the pointer moves left", () => {
    expect(draggedSize(500, 1000, 900, "left")).toBe(600);
    expect(draggedSize(500, 1000, 1100, "left")).toBe(400);
  });

  it("grows a panel resized from its right edge when the pointer moves right", () => {
    expect(draggedSize(300, 300, 350, "right")).toBe(350);
  });

  it("grows a drawer resized from its top edge when the pointer moves up", () => {
    expect(draggedSize(280, 600, 500, "top")).toBe(380);
    expect(draggedSize(280, 600, 650, "top")).toBe(230);
  });

  it("keeps the width within its bounds", () => {
    expect(clampToBounds(100, { min: 160, max: 560 })).toBe(160);
    expect(clampToBounds(900, { min: 160, max: 560 })).toBe(560);
  });
});
