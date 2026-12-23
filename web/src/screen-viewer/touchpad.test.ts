import { describe, expect, it } from "vite-plus/test";

import { movedPointer, tapOf } from "~/screen-viewer/touchpad";

const bounds = { left: 0, top: 0, right: 100, bottom: 50 };

describe("touchpad", () => {
  it("moves the pointer faster than the finger", () => {
    expect(movedPointer({ x: 10, y: 10 }, { x: 10, y: 5 }, bounds)).toEqual({ x: 26, y: 18 });
  });

  it("keeps the pointer on the screen", () => {
    expect(movedPointer({ x: 95, y: 45 }, { x: 50, y: 50 }, bounds)).toEqual({ x: 99, y: 49 });
    expect(movedPointer({ x: 5, y: 5 }, { x: -50, y: -50 }, bounds)).toEqual({ x: 0, y: 0 });
  });

  it("reads a quick one-finger tap as a left click", () => {
    expect(tapOf({ fingers: 1, travel: 2, durationMs: 120 })).toBe("left");
  });

  it("reads a quick two-finger tap as a right click", () => {
    expect(tapOf({ fingers: 2, travel: 4, durationMs: 150 })).toBe("right");
  });

  it("reads a drag or a long touch as no click", () => {
    expect(tapOf({ fingers: 1, travel: 30, durationMs: 120 })).toBeNull();
    expect(tapOf({ fingers: 1, travel: 2, durationMs: 600 })).toBeNull();
  });
});
