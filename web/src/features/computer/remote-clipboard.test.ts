import { describe, expect, it } from "vite-plus/test";

import { copiedText, isPasteShortcut, pasteKeys } from "~/features/computer/remote-clipboard";

const shortcut = { key: "v", ctrlKey: false, metaKey: false, altKey: false };

describe("remote clipboard", () => {
  it("treats Ctrl+V and Cmd+V as paste, but not plain V or Alt combinations", () => {
    expect(isPasteShortcut({ ...shortcut, ctrlKey: true })).toBe(true);
    expect(isPasteShortcut({ ...shortcut, key: "V", metaKey: true })).toBe(true);
    expect(isPasteShortcut(shortcut)).toBe(false);
    expect(isPasteShortcut({ ...shortcut, ctrlKey: true, altKey: true })).toBe(false);
  });

  it("lets go of a Mac Cmd key, then presses Ctrl+V on the remote screen", () => {
    expect(pasteKeys.map((key) => `${key.code}:${key.down ? "down" : "up"}`)).toEqual([
      "MetaLeft:up",
      "MetaLeft:up",
      "ControlLeft:down",
      "KeyV:down",
      "KeyV:up",
      "ControlLeft:up",
    ]);
  });

  it("reads the text noVNC reports for a remote copy", () => {
    expect(copiedText(new CustomEvent("clipboard", { detail: { text: "hello" } }))).toBe("hello");
    expect(copiedText(new CustomEvent("clipboard", { detail: { other: 1 } }))).toBeNull();
    expect(copiedText(new Event("clipboard"))).toBeNull();
  });
});
