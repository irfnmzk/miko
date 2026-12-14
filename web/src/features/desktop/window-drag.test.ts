import { describe, expect, it } from "vite-plus/test";

import {
  movedEnoughToDrag,
  isTitlebarPress,
  type PressOnPage,
} from "~/features/desktop/window-drag";

const pressOnHeader: PressOnPage = {
  button: 0,
  clientY: 20,
  topbarHeight: 52,
  onControl: false,
  inPopup: false,
  inDragRegion: false,
};

describe("window drag", () => {
  it("moves the window from an empty part of the top bar", () => {
    expect(isTitlebarPress(pressOnHeader)).toBe(true);
  });

  it("leaves buttons, links and inputs in the top bar working", () => {
    expect(isTitlebarPress({ ...pressOnHeader, onControl: true })).toBe(false);
  });

  it("ignores presses below the top bar", () => {
    expect(isTitlebarPress({ ...pressOnHeader, clientY: 200 })).toBe(false);
  });

  it("ignores the right and middle buttons", () => {
    expect(isTitlebarPress({ ...pressOnHeader, button: 2 })).toBe(false);
    expect(isTitlebarPress({ ...pressOnHeader, button: 1 })).toBe(false);
  });

  it("ignores menus and dialogs that reach the top bar", () => {
    expect(isTitlebarPress({ ...pressOnHeader, inPopup: true })).toBe(false);
  });

  it("moves the window from a full-screen view's own header", () => {
    expect(isTitlebarPress({ ...pressOnHeader, inPopup: true, inDragRegion: true })).toBe(true);
  });
});

describe("window drag threshold", () => {
  it("waits for the pointer to move before dragging, so a double click still arrives", () => {
    expect(movedEnoughToDrag({ x: 10, y: 10 }, { x: 11, y: 11 })).toBe(false);
    expect(movedEnoughToDrag({ x: 10, y: 10 }, { x: 13, y: 10 })).toBe(true);
  });
});
