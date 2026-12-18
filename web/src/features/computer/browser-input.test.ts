import { describe, expect, it } from "vite-plus/test";

import {
  heldButtonName,
  isPasteShortcut,
  keyInput,
  modifierBits,
  mouseInput,
  pagePointAt,
  pressedButtonName,
  wheelPixels,
} from "~/features/computer/browser-input";

const noModifiers = { altKey: false, ctrlKey: false, metaKey: false, shiftKey: false };

describe("browser input", () => {
  it("maps a click on a same-shaped picture straight to page pixels", () => {
    const box = { left: 10, top: 20, width: 640, height: 400 };
    expect(pagePointAt(330, 220, box, { width: 1280, height: 800 })).toEqual({ x: 640, y: 400 });
  });

  it("leaves out the bars beside a narrower page", () => {
    const box = { left: 0, top: 0, width: 1000, height: 400 };
    const page = { width: 800, height: 800 };
    expect(pagePointAt(300, 0, box, page)).toEqual({ x: 0, y: 0 });
    expect(pagePointAt(700, 400, box, page)).toEqual({ x: 800, y: 800 });
  });

  it("leaves out the bars above and below a wider page", () => {
    const box = { left: 0, top: 0, width: 400, height: 1000 };
    expect(pagePointAt(200, 500, box, { width: 800, height: 400 })).toEqual({ x: 400, y: 200 });
  });

  it("ignores a point on the bars", () => {
    const box = { left: 0, top: 0, width: 1000, height: 400 };
    expect(pagePointAt(100, 200, box, { width: 400, height: 400 })).toBeNull();
  });

  it("ignores a point before the first frame arrives", () => {
    const box = { left: 0, top: 0, width: 100, height: 100 };
    expect(pagePointAt(50, 50, box, { width: 0, height: 0 })).toBeNull();
  });

  it("packs modifiers the way chrome expects", () => {
    expect(modifierBits(noModifiers)).toBe(0);
    expect(modifierBits({ altKey: true, ctrlKey: true, metaKey: true, shiftKey: true })).toBe(15);
    expect(modifierBits({ ...noModifiers, ctrlKey: true, shiftKey: true })).toBe(10);
  });

  it("names the pressed and held buttons", () => {
    expect(pressedButtonName(0)).toBe("left");
    expect(pressedButtonName(2)).toBe("right");
    expect(pressedButtonName(4)).toBe("none");
    expect(heldButtonName(0)).toBe("none");
    expect(heldButtonName(4)).toBe("middle");
  });

  it("builds a mouse message", () => {
    expect(mouseInput("mousePressed", { x: 1, y: 2 }, "left", 2, 8)).toEqual({
      type: "mouse",
      event: "mousePressed",
      x: 1,
      y: 2,
      button: "left",
      clickCount: 2,
      modifiers: 8,
    });
  });

  it("types the character of a printable key on key down only", () => {
    const press = { ...noModifiers, shiftKey: true, key: "A", code: "KeyA" };
    expect(keyInput("keyDown", press)).toEqual({
      type: "key",
      event: "keyDown",
      key: "A",
      code: "KeyA",
      text: "A",
      modifiers: 8,
    });
    expect(keyInput("keyUp", press).text).toBe("");
  });

  it("types nothing for named keys and shortcuts", () => {
    expect(keyInput("keyDown", { ...noModifiers, key: "ArrowLeft", code: "ArrowLeft" }).text).toBe(
      "",
    );
    const copy = { ...noModifiers, ctrlKey: true, key: "c", code: "KeyC" };
    expect(keyInput("keyDown", copy).text).toBe("");
  });

  it("types characters outside the basic plane", () => {
    expect(keyInput("keyDown", { ...noModifiers, key: "😀", code: "" }).text).toBe("😀");
  });

  it("types a carriage return for enter so forms submit", () => {
    expect(keyInput("keyDown", { ...noModifiers, key: "Enter", code: "Enter" }).text).toBe("\r");
  });

  it("spots the paste shortcut", () => {
    expect(isPasteShortcut({ ...noModifiers, metaKey: true, key: "v", code: "KeyV" })).toBe(true);
    expect(isPasteShortcut({ ...noModifiers, key: "v", code: "KeyV" })).toBe(false);
  });

  it("turns line and page scrolling into pixels", () => {
    expect(wheelPixels(3, 0, 800)).toBe(3);
    expect(wheelPixels(3, 1, 800)).toBe(48);
    expect(wheelPixels(1, 2, 800)).toBe(800);
  });
});
