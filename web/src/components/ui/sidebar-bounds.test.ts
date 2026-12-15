import { describe, expect, it } from "vite-plus/test";

import {
  keyboardResizeStep,
  sidebarMaxWidth,
  sidebarMinWidth,
} from "~/components/ui/sidebar-bounds";

describe("sidebar width bounds", () => {
  it("lets the sidebar grow to 420 px on a wide window", () => {
    expect(sidebarMaxWidth(1600)).toBe(420);
  });

  it("caps the sidebar at 40 percent of a narrower window", () => {
    expect(sidebarMaxWidth(900)).toBe(360);
  });

  it("never caps the sidebar below its minimum width", () => {
    expect(sidebarMaxWidth(500)).toBe(sidebarMinWidth);
  });

  it("moves 16 px per arrow key and ignores other keys", () => {
    expect(keyboardResizeStep("ArrowRight")).toBe(16);
    expect(keyboardResizeStep("ArrowLeft")).toBe(-16);
    expect(keyboardResizeStep("Enter")).toBe(0);
  });
});
