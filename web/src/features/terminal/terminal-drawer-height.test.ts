import { describe, expect, it } from "vite-plus/test";

import {
  clampDrawerHeight,
  defaultDrawerHeight,
  minimumDrawerHeight,
  terminalDrawerMaxHeight,
} from "~/features/terminal/terminal-drawer-height";

describe("terminal drawer height", () => {
  it("caps the drawer at three quarters of the window", () => {
    expect(terminalDrawerMaxHeight({ viewportHeight: 1000 })).toBe(750);
  });

  it("leaves room for the chat header and the composer", () => {
    const layout = {
      viewportHeight: 1000,
      chatColumnHeight: 900,
      headerHeight: 48,
      composerHeight: 160,
    };
    expect(terminalDrawerMaxHeight(layout)).toBe(692);
  });

  it("never shrinks below its minimum unless the room is smaller", () => {
    expect(clampDrawerHeight(40, 600)).toBe(minimumDrawerHeight);
    expect(clampDrawerHeight(400, 120)).toBe(120);
  });

  it("falls back to the default height for a broken stored value", () => {
    expect(clampDrawerHeight(Number.NaN, 600)).toBe(defaultDrawerHeight);
  });
});
