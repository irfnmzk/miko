import { describe, expect, it } from "vite-plus/test";

import {
  rightPanelDefaultWidth,
  rightPanelMaxWidth,
  rightPanelMinWidth,
} from "~/features/panel/right-panel-bounds";

describe("right panel bounds", () => {
  it("starts at a little under two thirds of the window", () => {
    expect(rightPanelDefaultWidth(1600)).toBe(992);
  });

  it("leaves room for the chat column beside it", () => {
    expect(rightPanelMaxWidth(1600, 1344)).toBe(984);
    expect(rightPanelMaxWidth(1600)).toBe(1120);
  });

  it("never lets the maximum fall below the minimum", () => {
    expect(rightPanelMaxWidth(500, 400)).toBe(rightPanelMinWidth);
  });
});
